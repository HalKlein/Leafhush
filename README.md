<p align="center"><img src="internal/assets/icon256.png" width="88" alt="拾页 Logo"></p>
<h1 align="center">Leafhush · 拾页</h1>
<p align="center">一款轻量的 Windows 悬浮阅读器，支持 TXT / EPUB。</p>
<p align="center">像桌面歌词一样，读几行喜欢的文字。</p>

<p align="center">
  <a href="https://github.com/HalKlein/Leafhush/releases">下载程序</a> ·
  <a href="docs/USER_GUIDE.zh-CN.md">使用说明</a> ·
  <a href="docs/USER_GUIDE.en.md">English guide</a> ·
  <a href="CHANGELOG.md">更新记录</a>
</p>

![拾页桌面悬浮阅读效果：透明背景，文字像桌面歌词一样显示](docs/images/desktop-reading.png)

开始阅读后，书架自动收起，只在桌面留下少量文字。透明背景、不抢键盘焦点，可以放在任务栏上方、窗口边缘或自己习惯的位置，低调地读完几段。

![单行融入桌面，以及多行阅读时的悬停工具栏](docs/images/reading-modes.png)

*以上为阅读效果演示：阅读条与工具栏由程序实际组件渲染，桌面背景为演示场景。文字摘自朱自清《背影》，不包含用户桌面或私人文件。*

## 阅读时，只留下文字

- **像桌面歌词一样显示**：单行或多行悬浮，字体、颜色、透明度和每行字数均可调整。
- **低调隐蔽**：透明背景、隐藏书架、不抢焦点，让文字融入桌面；鼠标悬停时才出现工具栏。
- **随手移动与翻页**：按住文字拖动位置，滚轮翻段，双击隐藏；也可锁定阅读条位置。
- **一键隐藏 / 恢复**：默认 `Ctrl + Alt + B`，可在设置中修改。
- **按自己的节奏阅读**：支持自动翻段，隐藏后暂停计时，恢复后继续；每本书独立保存进度。

## 书籍管理

支持 TXT 和 EPUB。可以选择多本书、拖入多个文件，或选择文件夹递归导入子文件夹中的书籍，重复正文自动跳过。

双击书籍即可开始或继续阅读。右键可定位正文中的阅读位置、修改封面 / 名称 / 作者、打开文件所在位置，或移出书架。移出书架仅删除托管副本和进度，保留原始文件。

<details>
<summary>查看书架界面</summary>

![拾页书架界面](docs/images/library-light.png)

</details>

界面支持明暗主题及八种语言：简体中文、繁體中文、English、日本語、한국어、Deutsch、Français、Español。默认简体中文，可在「阅读设置 → 通用」切换。

## 下载与使用

1. 前往 [Releases](https://github.com/HalKlein/Leafhush/releases) 下载对应架构的 Windows 便携包：常见 Intel / AMD 电脑选择 **amd64**，Windows ARM 设备选择 **arm64**。
2. 解压后运行 `Leafhush.exe`，无需安装 .NET、Node.js 或 Go。
3. 导入书籍，双击开始阅读。主界面默认自动隐藏，可在「阅读设置 → 窗口」关闭此选项。

关闭书架窗口会收起到托盘；彻底退出请使用托盘菜单「退出拾页」。关于页面提供版本显示、手动检查更新和下载入口，启动时的自动检查可关闭。

| 操作 | 默认快捷键 |
| --- | --- |
| 上一段 | `Ctrl + Alt + PageUp` |
| 下一段 | `Ctrl + Alt + PageDown` |
| 隐藏全部窗口 / 恢复阅读 | `Ctrl + Alt + B` |
| 打开书架 | `Ctrl + Alt + H` |
| 开关自动阅读 | `Ctrl + Alt + A` |

更多操作见 [简体中文使用说明](docs/USER_GUIDE.zh-CN.md)。

## 数据与隐私

书架默认保存在 `%LOCALAPPDATA%\Leafhush`，包含设置、正文副本、封面和阅读进度。原始书籍不被修改，备份时请先退出程序，再复制整个数据目录。

书籍内容不上传，阅读可离线进行。开启更新检查时，程序仅请求本项目的 GitHub Releases API；可在通用设置或关于页面关闭。屏幕取色只在内存中采样，不保存截图。

可为测试或独立书架指定数据目录：

```powershell
Leafhush.exe --data-dir 'D:\Leafhush-Test'
Leafhush.exe --version
```

## 从源码构建

程序使用 **Go + [MyGo 原生 UI](https://mygo.run) + [Lobe MyGo](https://mygo.lobehub.com)**，不依赖 WebView 或内置浏览器。构建环境为 Windows 10 / 11（64 位）及 **Go 1.27.3 或更新版本**；依赖版本已锁定在 `go.mod` 和 `go.sum` 中。

```powershell
git clone https://github.com/HalKlein/Leafhush.git
cd Leafhush
go run ./cmd/leafhush
```

生成带应用图标、版本信息和 DPI 清单的便携包：

```powershell
.\build.ps1 -Package

# 使用独立安装的 Go 工具链
.\build.ps1 -Go 'C:\tools\go\bin\go.exe' -Version 0.1.3 -Package

# 为正在运行的旧版避开输出目录
.\build.ps1 -OutputDirectory '.\dist\preview' -Package
```

默认输出到 `dist/Leafhush-windows-amd64/`，同时生成版本化 ZIP 和 SHA-256 校验文件。使用 `-Architecture arm64` 可交叉编译 ARM64 版本。MyGo 固定为当前 Lobe MyGo 所需的兼容版本。

```powershell
go test ./...
go vet ./...

# 在隔离书架中验证真实原生窗口，并导出截图和 JSON 报告
go run ./cmd/smoke -output test-results/native
```

运行原生窗口验证前请退出其他 Leafhush 实例，避免默认全局快捷键冲突。贡献说明见 [CONTRIBUTING.md](CONTRIBUTING.md)，发布流程见 [docs/RELEASING.md](docs/RELEASING.md)。

<details>
<summary>工程目录</summary>

```text
cmd/leafhush/       程序入口
cmd/smoke/          原生窗口验证入口
internal/app/      原生界面、阅读会话与生命周期
internal/library/  TXT / EPUB 导入和本地书架
internal/reader/   字素分页、正文搜索与阅读计时
internal/i18n/     多语言词典
internal/platform/ Windows 窗口行为与屏幕取色
internal/update/   GitHub 发布版本检查
internal/assets/   应用与托盘图标
winres/            Windows 资源配置
docs/              使用、品牌与发布文档
.github/workflows/ 持续集成与草稿发布
```

</details>

## 格式与范围

TXT 支持 UTF-8、UTF-16、UTF-32 和 GB18030 / GBK 等常见编码。EPUB 按章节顺序提取文字，不还原原书排版、表格或插图，不支持 DRM 加密书籍和扫描版。单个文件及 EPUB 累计解压内容上限为 100 MiB。

当前面向 Windows。更新功能检查正式版本并打开对应发布页，由用户下载替换程序。旧版 C# 阅读器的数据独立保存，使用本程序时请重新导入原始书籍。

## 作者与许可

作者：**HalKlein** · [项目仓库](https://github.com/HalKlein/Leafhush)

采用 [MIT License](LICENSE)，第三方组件声明见 [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md)。
