//go:build windows

// Copyright (c) 2026 HalKlein.
// SPDX-License-Identifier: MIT
//
// 作者：HalKlein
// 文件职责：Windows 窗口焦点控制和内存取色。

// Package platform 封装操作系统相关的窗口行为与屏幕取色。
package platform

import (
	"context"
	"fmt"
	"syscall"
	"time"
	"unsafe"
)

var user32 = syscall.NewLazyDLL("user32.dll")
var gdi32 = syscall.NewLazyDLL("gdi32.dll")
var getWindowLong = user32.NewProc("GetWindowLongPtrW")
var setWindowLong = user32.NewProc("SetWindowLongPtrW")
var setWindowPos = user32.NewProc("SetWindowPos")
var getCursorPos = user32.NewProc("GetCursorPos")
var getAsyncKeyState = user32.NewProc("GetAsyncKeyState")
var getDC = user32.NewProc("GetDC")
var releaseDC = user32.NewProc("ReleaseDC")
var getPixel = gdi32.NewProc("GetPixel")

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

// Sample 保存鼠标物理屏幕坐标、中心颜色及其周围 9×9 的 COLORREF 像素。
// Pixels 按行排列，中心像素索引为 40；数据仅用于内存中的取色放大镜。
type Sample struct {
	X, Y   int
	Color  string
	Pixels [81]uint32
}

func down(key uintptr) bool { value, _, _ := getAsyncKeyState.Call(key); return value&0x8000 != 0 }

// PickColor 轮询鼠标附近的像素，单击左键确定，Esc 或右键取消。
// 普通取消返回空颜色和 nil；ctx 取消返回其错误。changed 在调用线程上执行，
// 调用方应在后台运行本函数，并将界面更新切回主线程；像素不保存到磁盘。
func PickColor(ctx context.Context, changed func(Sample)) (string, error) {
	ticker := time.NewTicker(40 * time.Millisecond)
	defer ticker.Stop()
	// 等待启动取色操作的那次左键先松开，避免立即选中按钮自身的颜色。
	released := false
	for {
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-ticker.C:
			if down(0x1b) || down(0x02) {
				return "", nil
			}
			left := down(0x01)
			if !left {
				released = true
			}
			var point struct{ X, Y int32 }
			ok, _, err := getCursorPos.Call(uintptr(unsafe.Pointer(&point)))
			if ok == 0 {
				return "", err
			}
			// 每次采样后立即释放屏幕 DC，不跨轮询周期持有系统绘图资源。
			dc, _, err := getDC.Call(0)
			if dc == 0 {
				return "", err
			}
			sample := Sample{X: int(point.X), Y: int(point.Y)}
			for y := -4; y <= 4; y++ {
				for x := -4; x <= 4; x++ {
					pixel, _, _ := getPixel.Call(dc, uintptr(int(point.X)+x), uintptr(int(point.Y)+y))
					sample.Pixels[(y+4)*9+x+4] = uint32(pixel)
				}
			}
			releaseDC.Call(0, dc)
			// COLORREF 的低三个字节依次为 R、G、B，与常见十六进制字符串顺序不同。
			pixel := sample.Pixels[40]
			sample.Color = fmt.Sprintf("#%02X%02X%02X", pixel&255, (pixel>>8)&255, (pixel>>16)&255)
			changed(sample)
			if left && released {
				return sample.Color, nil
			}
		}
	}
}
