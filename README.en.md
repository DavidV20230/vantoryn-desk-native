<p align="center"><a href="https://vantoryn-desk.pages.dev/"><img src="docs/desk-cover.svg" width="960" alt="Vantoryn Desk"></a></p>
<h1 align="center">Make the desktop your own</h1>
<p align="center">
  <a href="https://vantoryn-desk.pages.dev/#download"><img src="docs/nav-download-en.svg" alt="Download for Windows x64"></a>
  <a href="https://vantoryn-desk.pages.dev/#widget-showcase"><img src="docs/nav-gallery-en.svg" alt="Watch the desktop demo"></a>
</p>
<p align="center"><a href="README.md">繁體中文</a> · <b>English</b> · <a href="https://vantoryn-desk.pages.dev/ja/">日本語サイト</a></p>

Keep an FPS graph handy when you play, open a timer when you need to focus, and leave the weather where you can glance at it. **Pick the widgets you need today and give them a look you want to keep.**

## 01 / Pick your widgets

[![Real Vantoryn Desk screen: desktop widget picker](https://vantoryn-desk.pages.dev/assets/hero-native-v1/widget-picker.png)](https://vantoryn-desk.pages.dev/en/#widget-showcase)

*Actual app screenshot. [See the picker in motion and explore the widgets](https://vantoryn-desk.pages.dev/en/#widget-showcase).*

## 02 / Find a tool for what you're doing

<p align="center">
  <a href="https://vantoryn-desk.pages.dev/en/#showcase-gaming"><img src="https://vantoryn-desk.pages.dev/assets/widget-stills-native-v64/gaming.webp" width="190" alt="Actual Gaming Performance widget with FPS history and capture tools"></a>
  <a href="https://vantoryn-desk.pages.dev/en/#showcase-focus"><img src="https://vantoryn-desk.pages.dev/assets/widget-stills-native-v54/focus.webp" width="190" alt="Actual Focus Timer widget"></a>
</p>

- **A game suddenly feels choppy?** Open [Gaming Performance](https://vantoryn-desk.pages.dev/en/#showcase-gaming) to see the FPS trend, 1% low, and P95 frame time. Use Performance Workbench to check CPU and memory. FPS depends on the game, capture components, and Windows permissions.
- **Need to finish one thing?** Set a [Focus Timer](https://vantoryn-desk.pages.dev/en/#showcase-focus), keep your to-do list or a note at hand, then close the widgets you're done with.
- **Prefer fewer browser tabs?** Keep weather, clock, calendar, or news on the desktop. Stocks, indices, and BTC are for a quick glance; quotes can lag and are not a live trading feed.

<details>
<summary><b>Browse the widget index</b></summary>

| Category | Widgets |
| --- | --- |
| Performance and controls | Gaming Performance, System Monitor, Performance Workbench, Control Center, Auto Clean |
| Time and focus | Clock and alarms, Focus Timer, Calendar, To-do, Notes, Do Not Disturb |
| Information and websites | Weather, News, Stocks, Markets and Indices, BTC, Add Website |

</details>

## 03 / More than a wallpaper

[![Palette illustrations: Handheld, Rainy Window, and Berry Mochi](docs/theme-swatches.svg)](https://vantoryn-desk.pages.dev/en/#themes)

Try a handheld-game look, a rainy window, or a berry mochi theme. Themes pair backgrounds with matching buttons and feedback effects. You can also use your own background.

[Watch the theme previews →](https://vantoryn-desk.pages.dev/en/#themes)

## 04 / Ask Mimi where to start

In the source edition, ask Mimi how to use a widget and choose whether to open it. Ordinary commands need no model. If you already run a compatible Ollama model locally, try `recommend a widget: …`. It suggests widgets only and never downloads a model or executes the suggestion for you. [See Mimi on the official site →](https://vantoryn-desk.pages.dev/en/#mimi)

## Download or contribute

**Use the app:** [Download the Windows x64 installer](https://vantoryn-desk.pages.dev/en/#download). The official v9 installer is unsigned and is a separate distribution from the build produced from this repository. [Download notes](https://vantoryn-desk.pages.dev/en/#notes)

<details>
<summary><b>Build and test on Windows x64</b></summary>

Use Windows x64 and the Go version in [go.mod](go.mod). No personal configuration, API key, or local model is needed. macOS, Linux, and Windows ARM are not supported targets for this build.

~~~powershell
git clone https://github.com/DavidV20230/vantoryn-desk-native.git
cd vantoryn-desk-native
go build -mod=vendor -ldflags="-H windowsgui" -o VantorynDesk.exe ./cmd/vantoryn
go test -mod=vendor ./...
~~~

The source build uses separate settings. It excludes unverified theme and character media, the stock catalog, the native WebView2 loader, and the FPS service installer. Website widgets require available WebView2 components; FPS capture depends on Windows permissions and available PresentMon components. See [third-party notices](THIRD_PARTY.md).

</details>

**Help improve it:** [Contributing guide](CONTRIBUTING.md) · [Open an issue](https://github.com/DavidV20230/vantoryn-desk-native/issues/new/choose) · [Website feedback](https://vantoryn-desk.pages.dev/en/#feedback) · [Support on Ko-fi](https://ko-fi.com/davidv2023)

<sub>Project and brand: David V. Developed with AI assistance. Project code is <a href="LICENSE">MIT</a>; third-party materials keep their own licenses.</sub>
