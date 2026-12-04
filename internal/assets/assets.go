// Copyright (c) 2026 HalKlein.
// SPDX-License-Identifier: MIT
//
// 作者：HalKlein
// 文件职责：嵌入式应用、托盘和 GitHub 图标。

// Package assets 嵌入应用所需图标，避免运行时依赖外部资源路径。
package assets

import _ "embed"

// Icon 是用于主窗口和应用标识的 PNG 图标。
//
//go:embed icon256.png
var Icon []byte

// TrayIcon 是单独导出的托盘小图标，避免运行时缩放大图标。
//
//go:embed icon32.png
var TrayIcon []byte

// GitHub 是关于页面的 GitHub 品牌图标，第三方来源见 THIRD_PARTY_NOTICES.md。
//
//go:embed github.svg
var GitHub []byte
