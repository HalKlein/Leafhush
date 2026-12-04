//go:build !windows

// Copyright (c) 2026 HalKlein.
// SPDX-License-Identifier: MIT
//
// 作者：HalKlein
// 文件职责：非 Windows 平台的兼容占位接口。

// Package platform 在非 Windows 构建中提供接口一致的占位实现。
package platform

import (
	"context"
	"errors"
)

// NoActivate 在非 Windows 平台不修改窗口；当前发布目标为 Windows。
func NoActivate(uintptr) {}

// PickColor 明确报告非 Windows 平台尚不支持屏幕取色。
func PickColor(context.Context, func(Sample)) (string, error) {
	return "", errors.New("screen color picker is available on Windows")
}

// MonitorBounds 在非 Windows 平台不提供物理显示器边界。
func MonitorBounds(int64) (x, y, width, height int, ok bool) { return }
