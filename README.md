<p align="center"><a href="https://vantoryn-desk.pages.dev/"><img src="docs/desk-cover.svg" width="960" alt="Vantoryn Desk"></a></p>
<h1 align="center">把桌面變成自己喜歡的樣子</h1>
<p align="center">
  <a href="https://vantoryn-desk.pages.dev/#download"><img src="docs/nav-download-zh.svg" alt="下載 Windows x64 安裝版"></a>
  <a href="https://vantoryn-desk.pages.dev/#widget-showcase"><img src="docs/nav-gallery-zh.svg" alt="逛實機展示"></a>
</p>
<p align="center"><b>繁體中文</b> · <a href="README.en.md">English</a> · <a href="https://vantoryn-desk.pages.dev/ja/">日本語官網</a></p>

開遊戲就看幀數，想專心就開計時，平常留個天氣和月曆。想要清爽的桌面，不用把所有工具都打開。**只挑今天要用的，再選一套喜歡的背景和按鈕。**

## 01 / 從選單挑工具

[![Vantoryn Desk 實機截圖：桌面小工具選擇畫面](https://vantoryn-desk.pages.dev/assets/hero-native-v1/widget-picker.png)](https://vantoryn-desk.pages.dev/#widget-showcase)

*上圖為實際程式畫面。到官網看 [主選單操作與完整小工具展示](https://vantoryn-desk.pages.dev/#widget-showcase)。*

## 02 / 哪個小工具適合我？

<p align="center">
  <a href="https://vantoryn-desk.pages.dev/#showcase-gaming"><img src="https://vantoryn-desk.pages.dev/assets/widget-stills-native-v64/gaming.webp" width="190" alt="實機畫面：遊戲效能專家的 FPS 走勢與擷取工具"></a>
  <a href="https://vantoryn-desk.pages.dev/#showcase-focus"><img src="https://vantoryn-desk.pages.dev/assets/widget-stills-native-v54/focus.webp" width="190" alt="實機畫面：專注計時"></a>
</p>

- **遊戲打到一半突然卡？** 開 [遊戲效能專家](https://vantoryn-desk.pages.dev/#showcase-gaming)看 FPS 走勢，回頭對照 1% Low 和 P95 幀時間。也能開效能工作台，看 CPU、記憶體等系統資源。FPS 視相容的擷取元件、權限與遊戲而定。
- **只想專心做完一件事？** 用 [專注計時](https://vantoryn-desk.pages.dev/#showcase-focus)留一段專心做事的時間，搭配今日待辦和隨手筆記，做完就把不需要的工具收起來。
- **日常資訊不用一直切分頁。** 把天氣、時鐘、月曆或新聞放在手邊。股票、市場指數和 BTC 只供概覽，報價可能延遲，不適合當成即時交易資訊。

<details>
<summary><b>展開工具索引</b></summary>

| 分類 | 小工具 |
| --- | --- |
| 效能與管理 | 遊戲效能專家、系統監控、效能工作台、控制中心、自動清理 |
| 時間與專注 | 時鐘與鬧鐘、專注計時、月曆、今日待辦、隨手筆記、勿擾模式 |
| 資訊與網站 | 天氣預報、新聞快訊、股票走勢、市場與指數、BTC、新增網站 |

</details>

## 03 / 不只換桌布

[![風格配色示意：掌機冒險、窗邊慢雨、莓果麻糬](docs/theme-swatches.svg)](https://vantoryn-desk.pages.dev/#themes)

掌機冒險的像素感、窗邊慢雨的氣氛、莓果麻糬的配色。套用主題時，背景、按鈕和回饋特效可以一起換，也可以保留最喜歡的搭配，放上自己的背景。

[逛桌面主題與動態預覽 →](https://vantoryn-desk.pages.dev/#themes)

## 04 / 不知道從哪開始？問咪咪

在開源版可以問「天氣預報怎麼用？」先看說明，再自己決定要不要打開。一般指令不用模型；已有相容的本機 Ollama 模型時，可用「找工具：……」取得建議，不會替你執行或自動下載模型。[看官網的咪咪展示 →](https://vantoryn-desk.pages.dev/#mimi)

## 下載與參與開發

**想直接使用：** 到 [官網下載 Windows x64 安裝版](https://vantoryn-desk.pages.dev/#download)，不用編譯。官方 v9 安裝包目前未簽章，且和此 GitHub 開源建置並非同一個檔案。 [版本與安裝須知](https://vantoryn-desk.pages.dev/#notes)

### 開發者：從原始碼建置

<details>
<summary><b>展開 Windows x64 建置、測試與版本差異</b></summary>

請用 Windows x64 與 [go.mod](go.mod) 指定的 Go 版本。不需要個人設定檔、API 金鑰或本機模型。macOS、Linux 或 Windows ARM 不在目前支援範圍內。

~~~powershell
git clone https://github.com/DavidV20230/vantoryn-desk-native.git
cd vantoryn-desk-native
go build -mod=vendor -ldflags="-H windowsgui" -o VantorynDesk.exe ./cmd/vantoryn
go test -mod=vendor ./...
~~~

原始碼建置使用獨立設定目錄，不匯入正式版設定。不附未確認再散布權的主題或角色素材、股票清單資料、WebView2 原生載入器和 FPS 服務安裝包。網站工具需要可用的 WebView2；FPS 擷取視 Windows 權限與可用的 PresentMon 而定。請查閱 [第三方授權](THIRD_PARTY.md)。

</details>

**想一起改進：** [貢獻指南](CONTRIBUTING.md) · [開 GitHub Issue](https://github.com/DavidV20230/vantoryn-desk-native/issues/new/choose) · [官網直接回饋](https://vantoryn-desk.pages.dev/#feedback) · [Ko-fi 支持開發](https://ko-fi.com/davidv2023)

<sub>品牌與製作：David V｜以 AI 協助開發｜自有原始碼採 <a href="LICENSE">MIT</a>，第三方內容保留原授權。</sub>
