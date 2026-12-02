//go:build windows && amd64

package main

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

const fpsMSIName = "PresentMon-2.6.0.msi"
const fpsMSIHash = "0cb43d2622356c1e277a77f840887f9000cea4e2d4236c0850922fc204c6f820"
const fpsMSISize = 169672704
const fpsMSTName = "PresentMon-2.6.0-ServiceControl.mst"
const fpsMSTHash = "4cfcf15a34c74958d89ed60af6abfca58dcf9f6dc111953fa4e2382ecd4468a8"
const fpsMSIUpgradeCode = "{CD0D489E-0FE7-452D-90D9-F94F3F5FF410}"
const fpsOwnerMarker = ".vantoryn-fps-owned"
const fpsOwnerValue = "VantorynDesk-PresentMon-2.6.0"

var fpsMSIRelatedProducts = gameSystemDLL("msi.dll").NewProc("MsiEnumRelatedProductsW")

var bundledFPSInstaller embed.FS

var fpsShellExecuteEx = shell32.NewProc("ShellExecuteExW")
var fpsGetSystemDirectory = kernel32.NewProc("GetSystemDirectoryW")

type fpsShellInfo struct {
	size, mask                        uint32
	hwnd                              uintptr
	verb, file, parameters, directory *uint16
	show                              int32
	instance, idList                  uintptr
	class                             *uint16
	keyClass                          uintptr
	hotKey                            uint32
	icon, process                     uintptr
}

type fpsInstallResult uint8

const (
	fpsInstallNotStarted fpsInstallResult = iota
	fpsInstallFailed
	fpsInstallCancelled
	fpsInstallReady
	fpsInstallRestart
)

func fpsEmbeddedMSI() (io.ReadCloser, error) {
	return bundledFPSInstaller.Open("fps_payload/" + fpsMSIName)
}

func verifyFPSMSI(r io.Reader) error {
	h := sha256.New()
	n, err := io.Copy(h, io.LimitReader(r, fpsMSISize+1))
	if err != nil {
		return err
	}
	if n != fpsMSISize || hex.EncodeToString(h.Sum(nil)) != fpsMSIHash {
		return errors.New("bundled Intel MSI integrity mismatch")
	}
	return nil
}

// Admin consent is requested for the one pinned MSI and for nothing else.
func fpsInstallerArgs(path string) (string, error) {
	if !filepath.IsAbs(path) || filepath.VolumeName(path) == "" || strings.HasPrefix(path, "\\\\") || filepath.Base(path) != fpsMSIName || strings.ContainsAny(path, "\"\r\n\x00") {
		return "", errors.New("invalid local MSI path")
	}
	return "/i \"" + path + "\" /quiet /norestart REBOOT=ReallySuppress TRANSFORMS=\"" + filepath.Join(filepath.Dir(path), fpsMSTName) + "\" TRANSFORMSSECURE=1", nil
}

func stageFPSInstaller(root string) (string, func(), error) {
	if !filepath.IsAbs(root) || strings.HasPrefix(root, "\\\\") {
		return "", nil, errors.New("local staging directory required")
	}
	root, err := filepath.EvalSymlinks(root)
	if err != nil || strings.HasPrefix(root, "\\\\") {
		return "", nil, errors.New("local staging directory unavailable")
	}
	dir, err := os.MkdirTemp(root, "Vantoryn-FPS-")
	if err != nil {
		return "", nil, err
	}
	path := filepath.Join(dir, fpsMSIName)
	transform := filepath.Join(dir, fpsMSTName)
	dispose := func() { _ = os.Remove(path); _ = os.Remove(transform); _ = os.Remove(dir) }
	ptr, _ := syscall.UTF16PtrFromString(dir)
	guard, err := syscall.CreateFile(ptr, 0, syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE, nil, syscall.OPEN_EXISTING, 0x02200000, 0) // BACKUP_SEMANTICS | OPEN_REPARSE_POINT
	if err != nil {
		dispose()
		return "", nil, err
	}
	var info syscall.ByHandleFileInformation
	if err = syscall.GetFileInformationByHandle(guard, &info); err != nil || info.FileAttributes&0x400 != 0 {
		syscall.CloseHandle(guard)
		dispose()
		return "", nil, errors.New("staging directory is not trusted")
	}
	dispose = func() {
		_ = os.Remove(path)
		_ = os.Remove(transform)
		_ = syscall.CloseHandle(guard)
		_ = os.Remove(dir)
	}
	input, err := fpsEmbeddedMSI()
	if err != nil {
		dispose()
		return "", nil, err
	}
	defer input.Close()
	out, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		dispose()
		return "", nil, err
	}
	_, err = io.Copy(out, input)
	if e := out.Close(); err == nil {
		err = e
	}
	if err != nil {
		dispose()
		return "", nil, err
	}
	ptr, _ = syscall.UTF16PtrFromString(path)
	handle, err := syscall.CreateFile(ptr, syscall.GENERIC_READ, syscall.FILE_SHARE_READ, nil, syscall.OPEN_EXISTING, 0x00200000, 0)
	if err != nil {
		dispose()
		return "", nil, err
	}
	keep := os.NewFile(uintptr(handle), path)
	if err = syscall.GetFileInformationByHandle(handle, &info); err != nil || info.FileAttributes&0x410 != 0 {
		keep.Close()
		dispose()
		return "", nil, errors.New("unexpected staged MSI attributes")
	}
	if err = verifyFPSMSI(keep); err != nil {
		keep.Close()
		dispose()
		return "", nil, err
	}
	var transformHold *os.File
	mst, err := bundledFPSInstaller.ReadFile("fps_payload/" + fpsMSTName)
	if err == nil {
		if out, createErr := os.OpenFile(transform, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600); createErr == nil {
			_, err = out.Write(mst)
			if closeErr := out.Close(); err == nil {
				err = closeErr
			}
		} else {
			err = createErr
		}
	}
	if err == nil {
		handle, openErr := syscall.CreateFile(str(transform), syscall.GENERIC_READ, syscall.FILE_SHARE_READ, nil, syscall.OPEN_EXISTING, 0x00200000, 0)
		if openErr == nil {
			transformHold = os.NewFile(uintptr(handle), transform)
			h := sha256.New()
			var n int64
			if err = syscall.GetFileInformationByHandle(handle, &info); err == nil && info.FileAttributes&0x410 == 0 {
				n, err = io.Copy(h, io.LimitReader(transformHold, 20481))
				if err == nil && (n != 20480 || hex.EncodeToString(h.Sum(nil)) != fpsMSTHash) {
					err = errors.New("service setup transform integrity mismatch")
				}
			} else if err == nil {
				err = errors.New("unexpected staged transform attributes")
			}
		} else {
			err = openErr
		}
	}
	if err != nil {
		if transformHold != nil {
			_ = transformHold.Close()
		}
		_ = keep.Close()
		dispose()
		return "", nil, err
	}
	return path, func() { _ = transformHold.Close(); _ = keep.Close(); dispose() }, nil
}

func launchBundledFPSMSI(hwnd uintptr, path string) (uint32, error) {
	args, err := fpsInstallerArgs(path)
	if err != nil {
		return 0, err
	}
	var b [1024]uint16
	n, _, e := fpsGetSystemDirectory.Call(uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)))
	if n == 0 || n >= uintptr(len(b)) {
		return 0, e
	}
	system := syscall.UTF16ToString(b[:n])
	si := fpsShellInfo{mask: 0x40 | 0x100 | 0x400, hwnd: hwnd, verb: str("runas"), file: str(filepath.Join(system, "msiexec.exe")), parameters: str(args), directory: str(system), show: SW_HIDE}
	si.size = uint32(unsafe.Sizeof(si))
	r, _, err := fpsShellExecuteEx.Call(uintptr(unsafe.Pointer(&si)))
	runtime.KeepAlive(&si)
	if r == 0 {
		return 0, err
	}
	if si.process == 0 {
		return 0, errors.New("Windows Installer process unavailable")
	}
	proc := syscall.Handle(si.process)
	defer syscall.CloseHandle(proc)
	if code, err := syscall.WaitForSingleObject(proc, 0xffffffff); err != nil || code != 0 {
		return 0, fmt.Errorf("Windows Installer wait: %v", err)
	}
	var code uint32
	if err := syscall.GetExitCodeProcess(proc, &code); err != nil {
		return 0, err
	}
	return code, nil
}

func fpsInstallOutcome(code uint32, err error, ready bool) fpsInstallResult {
	switch {
	case errors.Is(err, syscall.Errno(1223)) || err == nil && code == 1602:
		return fpsInstallCancelled
	case err != nil:
		return fpsInstallFailed
	case (code == 0 || code == 3010) && ready:
		return fpsInstallReady
	case code == 3010:
		return fpsInstallRestart
	default:
		return fpsInstallFailed
	}
}

// Check for all versions in the vendor's upgrade family, not just a running service.
func fpsVendorProductAbsent() bool {
	var buf [39]uint16
	r, _, _ := fpsMSIRelatedProducts.Call(uintptr(unsafe.Pointer(str(fpsMSIUpgradeCode))), 0, 0, uintptr(unsafe.Pointer(&buf[0])))
	return r == 259 // ERROR_NO_MORE_ITEMS. Any error preserves possible pre-existing installs.
}

func fpsOwnedRoot(exe string) string {
	if !filepath.IsAbs(exe) || !strings.EqualFold(filepath.Base(exe), "VantorynDesk.exe") || !strings.EqualFold(filepath.Base(filepath.Dir(exe)), "Program") {
		return ""
	}
	dir := filepath.Dir(filepath.Dir(exe))
	marker := filepath.Join(dir, ".vantoryn-install")
	f, err := os.Open(marker)
	if err != nil {
		return ""
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, 65))
	if err != nil || strings.TrimSpace(string(data)) != "VantorynDesk-C202-Setup" {
		return ""
	}
	return dir
}

func fpsRuntimeStagingDir(exe string) (string, error) {
	root := fpsOwnedRoot(exe)
	if root == "" {
		return os.TempDir(), nil
	}
	dir := filepath.Join(root, "Program", "FPS-Runtime")
	if err := os.Mkdir(dir, 0700); err != nil && !errors.Is(err, os.ErrExist) {
		return "", err
	}
	full, err := filepath.EvalSymlinks(dir)
	if err != nil || !strings.EqualFold(full, dir) {
		return "", errors.New("FPS staging must remain inside the installed program")
	}
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		return "", errors.New("FPS staging directory unavailable")
	}
	return dir, nil
}

func rememberFPSOwner(exe string) {
	if root := fpsOwnedRoot(exe); root != "" {
		path := filepath.Join(root, fpsOwnerMarker)
		if f, e := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600); e == nil {
			_, _ = io.WriteString(f, fpsOwnerValue)
			_ = f.Close()
		}
	}
}

func activateBundledFPS(hwnd uintptr, phase func(int32)) fpsInstallResult {
	if pmRunServiceExists() {
		return fpsInstallReady
	}
	unlock, existing, lockErr := holdSingleInstance("VantorynDesk-Bundled-PresentMon-Enable-2.6.0")
	if lockErr != nil || existing {
		return fpsInstallFailed
	}
	defer unlock()
	if pmRunServiceExists() {
		return fpsInstallReady
	}
	if !fpsVendorProductAbsent() {
		return fpsInstallFailed
	}
	exe, _ := os.Executable()
	root, err := fpsRuntimeStagingDir(exe)
	if err != nil {
		return fpsInstallFailed
	}
	path, cleanup, err := stageFPSInstaller(root)
	if err != nil {
		return fpsInstallFailed
	}
	defer cleanup()
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	finish, err := initializeWebCOM()
	if err != nil {
		return fpsInstallFailed
	}
	defer finish()
	phase(2)
	code, err := launchBundledFPSMSI(hwnd, path)
	if err != nil || (code != 0 && code != 3010) {
		return fpsInstallOutcome(code, err, false)
	}
	rememberFPSOwner(exe)
	phase(3)
	deadline := time.Now().Add(12 * time.Second)
	for time.Now().Before(deadline) {
		if pmRunServiceExists() {
			return fpsInstallOutcome(code, nil, true)
		}
		time.Sleep(300 * time.Millisecond)
	}
	return fpsInstallOutcome(code, nil, pmRunServiceExists())
}

func (a *Application) chooseFPSConsent(hwnd uintptr) {
	if _, err := bundledFPSInstaller.ReadFile("fps_payload/" + fpsMSTName); err != nil {
		body := uiPick("開源建置不附 FPS 服務安裝程式。需要整合安裝時，請至官網下載正式版。", "开源构建不附 FPS 服务安装程序。需要集成安装时，请到官网下载正式版。", "The source build does not bundle the FPS service installer. Use the official download for bundled installation.", "ソース版には FPS サービスのインストーラーが同梱されていません。公式版をご利用ください。")
		title := "Vantoryn Desk"
		pMessageBox.Call(hwnd, uintptr(unsafe.Pointer(str(body))), uintptr(unsafe.Pointer(str(title))), MB_ICONWARNING)
		a.fpsConsentOffered = true
		return
	}
	if a.fpsConsentResult != nil || a.fpsConsentPromptOpen || a.fpsServiceReady || pmRunServiceExists() {
		return
	}
	a.fpsConsentOffered = true
	a.fpsConsentPromptOpen = true
	defer func() { a.fpsConsentPromptOpen = false }()
	body := uiPick(
		"Windows 尚未允許直接擷取 FPS。要啟用 APP 內附的 Intel PresentMon 服務嗎？\n\n不用上網下載，也不用設定 Steam。選「是」後，Windows 可能要求管理員確認。選「否」仍可使用其他功能。",
		"Windows 尚未允许直接采集 FPS。要启用 App 内置的 Intel PresentMon 服务吗？\n\n不需下载或设置 Steam。点“是”后，Windows 可能要求管理员确认。",
		"Windows did not allow direct FPS capture. Enable the Intel PresentMon service included in this app?\n\nNo extra download or Steam setup. Windows may request administrator approval. Other tools still work if you decline.",
		"Windows が直接の FPS 計測を許可していません。アプリに同梱の Intel PresentMon サービスを有効にしますか？\n\n追加ダウンロードや Steam 設定は不要です。Windows の管理者確認が表示される場合があります。")
	title := uiPick("啟用 FPS 擷取", "启用 FPS 采集", "Enable FPS capture", "FPS 計測を有効にする")
	button, _, _ := pMessageBox.Call(hwnd, uintptr(unsafe.Pointer(str(body))), uintptr(unsafe.Pointer(str(title))), MB_YESNO|MB_ICONWARNING|MB_DEFBUTTON2)
	if button != IDYES {
		return
	}
	result := make(chan fpsInstallResult, 1)
	a.fpsConsentResult = result
	a.fpsInstallStatus = fpsInstallNotStarted
	progress := a.showFPSProgress(hwnd)
	go func() { result <- activateBundledFPS(hwnd, progress) }()
	invalidate(hwnd)
}

func (a *Application) pollFPSConsent() {
	if a.fpsConsentResult == nil {
		return
	}
	select {
	case result := <-a.fpsConsentResult:
		a.fpsConsentResult = nil
		a.fpsInstallStatus = result
		a.finishFPSProgress(result)
		if result == fpsInstallReady {
			a.fpsServiceReady = true
			if a.fpsSetupCancel != nil {
				a.fpsSetupCancel()
				a.fpsSetupCancel = nil
				a.fpsSetupResult = nil
			}
			a.fpsSetup = fpsNotChecked
			a.pmLastTry = time.Time{}
			a.pmLastTryPID = 0
			if a.handles["gaming"] != 0 {
				a.stepPMService()
			}
		}
		a.redrawWidgets("gaming")
	default:
	}
}
