//go:build windows

package main

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha512"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unsafe"
)

// Nothing is downloaded until the user clicks the visible Install button and
// accepts the native Windows confirmation dialog. The library comes solely
// from Microsoft's official NuGet feed and is checked against NuGet's SHA-512.
const webViewNuGetBase = "https://api.nuget.org/v3-flatcontainer/microsoft.web.webview2"

func (a *Application) installWebLoaderInteractive(hwnd uintptr) {
	if a.webInstallBusy {
		return
	}
	question := str(uiPick(
		"第一次內嵌顯示網站，需要從 Microsoft 官方 NuGet 下載 WebView2 元件。\n只會安裝 WebView2Loader.dll 到本程式的快取資料夾。\n\n現在下載嗎？",
		"首次内嵌显示网站需要从 Microsoft 官方 NuGet 下载 WebView2 组件。\n只会将 WebView2Loader.dll 安装到此应用的缓存文件夹。\n\n现在下载吗？",
		"To show embedded websites, download WebView2 from Microsoft’s official NuGet feed.\nOnly WebView2Loader.dll will be added to this app’s cache folder.\n\nDownload now?",
		"サイトを初めて埋め込むには、Microsoft の公式 NuGet から WebView2 をダウンロードする必要があります。\nこのアプリのキャッシュフォルダーに WebView2Loader.dll のみを追加します。\n\n今すぐダウンロードしますか？",
	))
	caption := str(uiText("Vantoryn Desk · 內嵌網站"))
	answer, _, _ := pMessageBox.Call(hwnd, uintptr(unsafe.Pointer(question)), uintptr(unsafe.Pointer(caption)), MB_YESNO|MB_ICONWARNING)
	if answer != IDYES {
		return
	}
	a.webInstallBusy = true
	for id := range a.webViews {
		a.setWebError(id, "正在取得 Microsoft WebView2 元件…")
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 95*time.Second)
		defer cancel()
		path, err := installOfficialWebViewLoader(ctx)
		a.webInstallMu.Lock()
		a.webInstallPath = path
		a.webInstallErr = err
		a.webInstallMu.Unlock()
		pPostMessage.Call(a.hwnd, WM_USER+21, 0, 0)
	}()
}
func (a *Application) finishWebLoaderInstall() {
	a.webInstallMu.Lock()
	err := a.webInstallErr
	a.webInstallMu.Unlock()
	a.webInstallBusy = false
	if err != nil {
		for id := range a.webViews {
			a.setWebError(id, "元件安裝失敗，可點擊重試")
		}
		message(a.hwnd, "WebView2 安裝失敗", err.Error())
		return
	}
	a.webEnvInit = false
	for id := range a.webViews {
		a.startEmbeddedWebView(id)
	}
}
func installOfficialWebViewLoader(ctx context.Context) (string, error) {
	client := &http.Client{Timeout: 35 * time.Second}
	read := func(link string, limit int64) ([]byte, error) {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, link, nil)
		if err != nil {
			return nil, err
		}
		res, err := client.Do(req)
		if err != nil {
			return nil, err
		}
		defer res.Body.Close()
		if res.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("Microsoft 套件服務回傳 HTTP %d", res.StatusCode)
		}
		body, err := io.ReadAll(io.LimitReader(res.Body, limit+1))
		if err != nil {
			return nil, err
		}
		if int64(len(body)) > limit {
			return nil, errors.New("官方套件超出允許大小")
		}
		return body, nil
	}
	index, err := read(webViewNuGetBase+"/index.json", 1<<20)
	if err != nil {
		return "", err
	}
	var listing struct {
		Versions []string `json:"versions"`
	}
	if err = json.Unmarshal(index, &listing); err != nil {
		return "", err
	}
	version := ""
	for i := len(listing.Versions) - 1; i >= 0; i-- {
		v := listing.Versions[i]
		if strings.HasPrefix(v, "1.0.") && !strings.ContainsAny(v, "-+") {
			version = v
			break
		}
	}
	if version == "" {
		return "", errors.New("找不到可用的 WebView2 正式版本")
	}
	base := webViewNuGetBase + "/" + version + "/microsoft.web.webview2." + version + ".nupkg"
	pkg, err := read(base, 80<<20)
	if err != nil {
		return "", err
	}
	// NuGet exposes the authoritative SHA-512 in its catalogue record. The
	// historical .nupkg.sha512 sidecar is not available for every package.
	registration, err := read("https://api.nuget.org/v3/registration5-semver1/microsoft.web.webview2/index.json", 8<<20)
	if err != nil {
		return "", fmt.Errorf("無法取得官方套件目錄：%w", err)
	}
	var registry struct {
		Items []struct {
			ID    string `json:"@id"`
			Items []struct {
				CatalogEntry struct {
					ID      string `json:"@id"`
					Version string `json:"version"`
				} `json:"catalogEntry"`
			} `json:"items"`
		} `json:"items"`
	}
	if err = json.Unmarshal(registration, &registry); err != nil {
		return "", err
	}
	catalogURL := ""
	for _, page := range registry.Items {
		entries := page.Items
		if len(entries) == 0 && strings.HasPrefix(page.ID, "https://api.nuget.org/") {
			data, e := read(page.ID, 8<<20)
			if e != nil {
				continue
			}
			var expanded struct {
				Items []struct {
					CatalogEntry struct {
						ID      string `json:"@id"`
						Version string `json:"version"`
					} `json:"catalogEntry"`
				} `json:"items"`
			}
			if json.Unmarshal(data, &expanded) == nil {
				entries = expanded.Items
			}
		}
		for _, item := range entries {
			if item.CatalogEntry.Version == version && strings.HasPrefix(item.CatalogEntry.ID, "https://api.nuget.org/") {
				catalogURL = item.CatalogEntry.ID
				break
			}
		}
		if catalogURL != "" {
			break
		}
	}
	if catalogURL == "" {
		return "", errors.New("找不到官方 NuGet 套件校驗目錄")
	}
	catalog, err := read(catalogURL, 1<<20)
	if err != nil {
		return "", err
	}
	var record struct {
		PackageHash string `json:"packageHash"`
		Algorithm   string `json:"packageHashAlgorithm"`
		Authors     string `json:"authors"`
	}
	if err = json.Unmarshal(catalog, &record); err != nil {
		return "", err
	}
	if record.Algorithm != "SHA512" || record.Authors != "Microsoft" || record.PackageHash == "" {
		return "", errors.New("官方 NuGet 套件校驗資料不完整")
	}
	sum := sha512.Sum512(pkg)
	expected := record.PackageHash
	if expected != base64.StdEncoding.EncodeToString(sum[:]) {
		return "", errors.New("官方 WebView2 套件 SHA-512 不一致，已拒絕載入")
	}
	archive, err := zip.NewReader(bytes.NewReader(pkg), int64(len(pkg)))
	if err != nil {
		return "", err
	}
	var dllContent []byte
	for _, file := range archive.File {
		if strings.EqualFold(file.Name, "runtimes/win-x64/native/WebView2Loader.dll") {
			if file.UncompressedSize64 > 10<<20 {
				return "", errors.New("WebView2 元件異常過大")
			}
			rc, e := file.Open()
			if e != nil {
				return "", e
			}
			dllContent, e = io.ReadAll(io.LimitReader(rc, 10<<20))
			_ = rc.Close()
			if e != nil {
				return "", e
			}
			break
		}
	}
	if len(dllContent) < 4096 || !bytes.HasPrefix(dllContent, []byte{'M', 'Z'}) {
		return "", errors.New("套件內未找到 Windows x64 WebView2Loader.dll")
	}
	dest, err := webLoaderCachePath()
	if err != nil {
		return "", err
	}
	if err = os.MkdirAll(filepath.Dir(dest), 0700); err != nil {
		return "", err
	}
	temp := dest + ".tmp"
	if err = os.WriteFile(temp, dllContent, 0600); err != nil {
		return "", err
	}
	if err = os.Rename(temp, dest); err != nil {
		_ = os.Remove(temp)
		return "", err
	}
	return dest, nil
}
