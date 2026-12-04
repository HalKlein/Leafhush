//go:build windows

// Copyright (c) 2026 HalKlein.
// SPDX-License-Identifier: MIT
//
// 作者：HalKlein
// 文件职责：Windows 窗口焦点控制和内存取色。

// Package platform 封装操作系统相关的窗口行为与屏幕取色。
package platform

import "syscall"

var user32 = syscall.NewLazyDLL("user32.dll")
var gdi32 = syscall.NewLazyDLL("gdi32.dll")
var getWindowLong = user32.NewProc("GetWindowLongPtrW")
var setWindowLong = user32.NewProc("SetWindowLongPtrW")
var setWindowPos = user32.NewProc("SetWindowPos")

// NoActivate 将阅读条或取色放大镜设为不抢占焦点的工具窗口。
// window 必须是有效的 Windows 原生窗口句柄；调用方仍需使用 ShowInactive 显示。
func NoActivate(window uintptr) {
	style, _, _ := getWindowLong.Call(window, ^uintptr(19))
	// ^uintptr(19) 表示指针宽度下的 GWL_EXSTYLE(-20)，兼容 amd64 和 arm64。
	// 保留原扩展样式，再加入 WS_EX_NOACTIVATE 与 WS_EX_TOOLWINDOW。
	setWindowLong.Call(window, ^uintptr(19), style|0x08000000|0x80)
	// 刷新窗口样式，不激活、不移动、不缩放，也不改变已有的 Z 序。
	setWindowPos.Call(window, 0, 0, 0, 0, 0, 0x0020|0x0010|0x0004|0x0002|0x0001)
}
