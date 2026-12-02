# Vantoryn Desk

[![Vantoryn Desk 像素風專案封面](docs/desk-cover.svg)](https://vantoryn-desk.pages.dev/)

**把常用的小工具留在桌面。** Vantoryn Desk 是 David V 的 Windows 桌面小工具組。玩遊戲時看 FPS，工作時開待辦和專注計時，下班後換一套桌面主題。

[下載 Windows x64 安裝版](https://vantoryn-desk.pages.dev/#download) · [看實機展示](https://vantoryn-desk.pages.dev/) · [回報問題](https://vantoryn-desk.pages.dev/#feedback) · [支持 David V](https://ko-fi.com/davidv2023)

| 想做什麼？ | 可以從哪裡開始？ |
| --- | --- |
| 看遊戲流暢度 | 遊戲效能專家：FPS、1% Low、P95 幀時間 |
| 專心做件事 | 今日待辦、專注計時、隨手筆記 |
| 看桌面日常資訊 | 天氣、時鐘、月曆、新聞、股票與 BTC |
| 不確定工具怎麼用 | 問咪咪「遊戲效能報告怎麼用」，再選擇要不要開啟 |

[English introduction](README.en.md)

## 使用者：直接下載

不是開發者就不用編譯。請從官網下載 Windows x64 安裝版。安裝包與開源建置不是同一個檔案；安裝包可包含獨立授權的素材和元件，且目前尚未簽章。報價可能延遲，不適合用來下單。

## 開發者：從原始碼建置

需要 Windows x64 和 Go（見 go.mod）。目前不宣稱支援 macOS、Linux 或 Windows ARM。建置不需要個人的設定檔、API 金鑰或已安裝的小模型。

~~~powershell
go build -mod=vendor -ldflags="-H windowsgui" -o VantorynDesk.exe ./cmd/vantoryn
go test -mod=vendor ./...
~~~

原始碼建置使用自己的設定目錄，不自動匯入正式版的設定。不附尚未確認再散布權的主題／角色素材、股票清單資料、WebView2 原生載入器或 FPS 服務安裝包。能否擷取 FPS 取決於 Windows 權限和可用的 PresentMon。網站類小工具需要可用的 WebView2 元件。詳見 [第三方授權](THIRD_PARTY.md)。

## 咪咪怎麼用

問「天氣預報怎麼用」會先看到說明，不必先開工具。說「打開控制中心」才開啟。一般指令不需要模型；在本機已啟動相容的 Ollama 小模型時，也可以說「找工具：我想知道桌面為什麼卡」，咪咪只推薦工具，點選才開啟。不會自動下載模型。

## 一起改進

歡迎修正小工具、補翻譯、加測試或回報縮放問題。請看 [貢獻指南](CONTRIBUTING.md)。自有程式碼採 [MIT](LICENSE)，第三方內容保留原授權。規劃與品牌：David V；程式使用 AI 協助製作。