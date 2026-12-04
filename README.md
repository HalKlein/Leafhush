<p align="center"><img src="internal/assets/icon256.png" width="96" alt="Leafhush logo"></p>
<h1 align="center">Leafhush · 拾页</h1>
<p align="center">让阅读，轻一点。<br>A lightweight reader in the corner of your desktop.</p>

[简体中文使用说明](docs/USER_GUIDE.zh-CN.md) · [English guide](docs/USER_GUIDE.en.md) · [Contributing](CONTRIBUTING.md) · [Changelog](CHANGELOG.md)

Leafhush is a small Windows desktop ebook reader written in Go, with **MyGo native UI** and **Lobe MyGo** components. Its floating text strip lets you read a few lines without taking keyboard focus from your current app. No WebView, JavaScript runtime, or bundled browser is used by the application.

![Leafhush library](docs/images/library-light.png)

## Features

- TXT and EPUB, including UTF-8, UTF-16, UTF-32 and GB18030 / GBK text.
- Select several books, drop several files, or recursively scan a folder and its subfolders.
- Content-based deduplication, per-book progress and atomic local storage.
- Double-click a book to read. Optionally hide the main window when reading starts.
- Right-click to read, find a passage, edit title / author / cover, reveal the original file, or remove the managed copy.
- Transparent, movable reading strip with adjustable font, color, opacity, line length and line count.
- Automatic reading, global shortcuts, quick hide, tray menu, position locking and screen color picker.
- Light / dark appearance and eight interface languages: 简体中文, 繁體中文, English, 日本語, 한국어, Deutsch, Français, Español.
- Optional startup update checks against this project's public GitHub Releases. Updates are downloaded from the release page with your confirmation.

## Run

Download a Windows portable ZIP from [Releases](https://github.com/HalKlein/Leafhush/releases), extract it, then run `Leafhush.exe`. An administrator account, .NET, Node.js and Go are not required to run a release.

The initial language is Simplified Chinese. Select **Settings → General → Interface language** to change it.

## Build from source

Requires **Go 1.27.3 or later** and Windows 10 / 11 (64-bit). Dependencies are pinned in `go.mod` and `go.sum`. MyGo is pinned to the version required by the selected Lobe MyGo revision to keep their native widget APIs compatible.

```powershell
git clone https://github.com/HalKlein/Leafhush.git
cd Leafhush
go run ./cmd/leafhush
```

Build an optimized portable release with an embedded Windows icon, version information and DPI manifest:

```powershell
.\build.ps1 -Package
# A separately installed SDK can be selected explicitly:
.\build.ps1 -Go 'C:\tools\go\bin\go.exe' -Version 0.1.2 -Package
```

Output: `dist/Leafhush-windows-amd64/Leafhush.exe`, a versioned ZIP, and its SHA-256 checksum. `build/`, `dist/`, local data and test output are ignored by Git.

```powershell
go test ./...
go vet ./...
# Real native-window checks, screenshots and JSON report in an isolated library:
go run ./cmd/smoke -output test-results/native
```

The native smoke tool opens test windows briefly and registers the default shortcuts while running. Close any other Leafhush instance before using it.

## Repository layout

```text
cmd/leafhush/        Application entry point
cmd/smoke/          Native-window integration checks
internal/app/       Native views and application lifecycle
internal/library/   TXT / EPUB import and local persistence
internal/reader/    Grapheme-safe pagination, search and timing
internal/i18n/      Embedded translation catalogs
internal/platform/ Windows non-activating windows and screen color sampling
internal/update/   Public GitHub release checks
internal/assets/   Embedded app and project icons
winres/             Windows resource configuration
docs/               User and release documentation
.github/workflows/  CI and tagged release builds
```

## Local data and privacy

By default the library lives in `%LOCALAPPDATA%\Leafhush`. Books and custom covers are copied into that directory; originals are not modified or removed. The right-click location action prefers the original file and falls back to the managed copy if it no longer exists.

Book content is never uploaded. Reading is offline. When enabled, update checks send only a standard HTTP request to the public GitHub Releases API. Disable them in General settings or About. The screen color picker samples pixels in memory and does not write screenshots.

Use an isolated directory for testing or a separate library:

```powershell
Leafhush.exe --data-dir 'D:\Leafhush-Test'
Leafhush.exe --version
```

## Scope

This release targets Windows. EPUB is imported as text in spine order; DRM, scanned books, original page styling, tables and illustrations are not reading content. Each file and the total uncompressed EPUB data are limited to 100 MB. The updater checks releases and opens their download page; it does not replace a running executable silently. Data from the earlier C# reader is kept separate; reimport the original books into Leafhush.

## License

[MIT](LICENSE), copyright HalKlein. See [third-party notices](THIRD_PARTY_NOTICES.md).
