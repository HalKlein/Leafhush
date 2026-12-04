//go:build windows

// Copyright (c) 2026 HalKlein.
// SPDX-License-Identifier: MIT
//
// 作者：HalKlein
// 文件职责：可复用的整块屏幕采样，以及不依赖窗口焦点的 Esc 取消。

package platform

import (
	"context"
	"fmt"
	"runtime"
	"time"
	"unsafe"
)

var (
	getCursorPos       = user32.NewProc("GetCursorPos")
	getAsyncKeyState   = user32.NewProc("GetAsyncKeyState")
	getDC              = user32.NewProc("GetDC")
	releaseDC          = user32.NewProc("ReleaseDC")
	registerHotKey     = user32.NewProc("RegisterHotKey")
	unregisterHotKey   = user32.NewProc("UnregisterHotKey")
	peekMessage        = user32.NewProc("PeekMessageW")
	getMonitorInfo     = user32.NewProc("GetMonitorInfoW")
	createCompatibleDC = gdi32.NewProc("CreateCompatibleDC")
	createDIBSection   = gdi32.NewProc("CreateDIBSection")
	selectObject       = gdi32.NewProc("SelectObject")
	deleteObject       = gdi32.NewProc("DeleteObject")
	deleteDC           = gdi32.NewProc("DeleteDC")
	bitBlt             = gdi32.NewProc("BitBlt")
	gdiFlush           = gdi32.NewProc("GdiFlush")
)

const pickerEscapeID = 0x4c48

// pickerGate 让同一进程的连续取色会话依次释放临时 Esc 和 GDI 资源，避免快速重开时冲突。
var pickerGate = make(chan struct{}, 1)

type pickerMessage struct {
	Window  uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Point   struct{ X, Y int32 }
	Private uint32
}

type bitmapHeader struct {
	Size                         uint32
	Width, Height                int32
	Planes, BitCount             uint16
	Compression, ImageSize       uint32
	XPelsPerMeter, YPelsPerMeter int32
	ColorsUsed, ColorsImportant  uint32
}

// pixelCapture 在整个会话中复用 DC 和自顶向下的 DIB，每帧只进行一次 BitBlt。
type pixelCapture struct {
	screen, memory, bitmap, previous uintptr
	bits                             unsafe.Pointer
}

func newPixelCapture() (*pixelCapture, error) {
	c := &pixelCapture{}
	var err error
	c.screen, _, err = getDC.Call(0)
	if c.screen == 0 {
		return nil, fmt.Errorf("screen DC: %w", err)
	}
	c.memory, _, err = createCompatibleDC.Call(c.screen)
	if c.memory == 0 {
		c.close()
		return nil, fmt.Errorf("capture DC: %w", err)
	}
	header := bitmapHeader{Size: uint32(unsafe.Sizeof(bitmapHeader{})), Width: 9, Height: -9, Planes: 1, BitCount: 32}
	c.bitmap, _, err = createDIBSection.Call(c.screen, uintptr(unsafe.Pointer(&header)), 0, uintptr(unsafe.Pointer(&c.bits)), 0, 0)
	if c.bitmap == 0 || c.bits == nil {
		c.close()
		return nil, fmt.Errorf("capture bitmap: %w", err)
	}
	c.previous, _, err = selectObject.Call(c.memory, c.bitmap)
	if c.previous == 0 || c.previous == ^uintptr(0) {
		c.previous = 0
		c.close()
		return nil, fmt.Errorf("select bitmap: %w", err)
	}
	return c, nil
}

func (c *pixelCapture) close() {
	if c.previous != 0 {
		selectObject.Call(c.memory, c.previous)
	}
	if c.bitmap != 0 {
		deleteObject.Call(c.bitmap)
	}
	if c.memory != 0 {
		deleteDC.Call(c.memory)
	}
	if c.screen != 0 {
		releaseDC.Call(0, c.screen)
	}
	*c = pixelCapture{}
}

func (c *pixelCapture) read(x, y int) (Sample, error) {
	return c.readFrom(c.screen, x, y)
}

func (c *pixelCapture) readFrom(source uintptr, x, y int) (Sample, error) {
	values := unsafe.Slice((*uint32)(c.bits), 81)
	clear(values) // 屏幕边缘之外的像素不能遗留上一帧的数据。
	ok, _, err := bitBlt.Call(c.memory, 0, 0, 9, 9, source, uintptr(x-4), uintptr(y-4), 0x00cc0020|0x40000000)
	if ok == 0 {
		return Sample{}, fmt.Errorf("capture pixels: %w", err)
	}
	// GDI 可能批量执行绘图，读取 DIB 内存前必须同步完成本帧复制。
	if ok, _, err = gdiFlush.Call(); ok == 0 {
		return Sample{}, fmt.Errorf("flush pixels: %w", err)
	}
	sample := Sample{X: x, Y: y}
	for i, pixel := range values {
		sample.Pixels[i] = dibToColorRef(pixel)
	}
	pixel := sample.Pixels[40]
	sample.Color = fmt.Sprintf("#%02X%02X%02X", pixel&255, (pixel>>8)&255, (pixel>>16)&255)
	return sample, nil
}

func down(key uintptr) bool { value, _, _ := getAsyncKeyState.Call(key); return value&0x8000 != 0 }

// pickerEscapePending 读取线程消息队列。按下再松开 Esc 的事件仍保留在队列中，
// 不会像 GetAsyncKeyState 的瞬时高位轮询那样漏掉短按。
func pickerEscapePending() bool {
	var message pickerMessage
	for {
		ok, _, _ := peekMessage.Call(uintptr(unsafe.Pointer(&message)), 0, 0x0312, 0x0312, 1)
		if ok == 0 {
			return false
		}
		if message.WParam == pickerEscapeID {
			return true
		}
	}
}

// PickColor 批量采样鼠标附近的像素，左键确认，Esc 或右键取消。
// 临时全局 Esc 只在此会话的工作线程注册；退出时自动注销，无需放大镜获得焦点。
// changed 在工作线程调用，应快速返回，由界面合并更新。采样不会保存到磁盘。
func PickColor(ctx context.Context, changed func(Sample)) (string, error) {
	select {
	case pickerGate <- struct{}{}:
		defer func() { <-pickerGate }()
	case <-ctx.Done():
		return "", ctx.Err()
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := ctx.Err(); err != nil {
		return "", err
	}
	// 创建本线程的消息队列，再注册不重复触发的 Esc。
	var message pickerMessage
	peekMessage.Call(uintptr(unsafe.Pointer(&message)), 0, 0, 0, 0)
	// 工作线程可能由 Go 运行时复用，先排除上一会话尚未消费的热键消息。
	for pickerEscapePending() {
	}
	if ok, _, err := registerHotKey.Call(0, pickerEscapeID, 0x4000, 0x1b); ok == 0 {
		return "", fmt.Errorf("register picker Escape: %w", err)
	}
	defer unregisterHotKey.Call(0, pickerEscapeID)
	capture, err := newPixelCapture()
	if err != nil {
		return "", err
	}
	defer capture.close()
	ticker := time.NewTicker(time.Second / 120)
	defer ticker.Stop()
	released := false
	var last Sample
	var sampledAt time.Time
	for {
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-ticker.C:
			// 采样可能跨过一个时钟周期，使用实际时间而非积压 tick 的旧时间。
			now := time.Now()
			if pickerEscapePending() || down(0x1b) || down(0x02) {
				return "", nil
			}
			left := down(0x01)
			if !left {
				released = true
			}
			var point struct{ X, Y int32 }
			if ok, _, err := getCursorPos.Call(uintptr(unsafe.Pointer(&point))); ok == 0 {
				return "", fmt.Errorf("cursor position: %w", err)
			}
			x, y := int(point.X), int(point.Y)
			picking := left && released
			interval := time.Second / 60
			if x == last.X && y == last.Y {
				interval = 100 * time.Millisecond
			}
			if !picking && !sampledAt.IsZero() && now.Sub(sampledAt) < interval {
				continue
			}
			last, err = capture.read(x, y)
			if err != nil {
				return "", err
			}
			sampledAt = now
			// 采样期间发生的 Esc / 取消必须优先于确认或预览。
			if err := ctx.Err(); err != nil {
				return "", err
			}
			if pickerEscapePending() || down(0x1b) || down(0x02) {
				return "", nil
			}
			if picking {
				return last.Color, nil
			}
			if changed != nil {
				changed(last)
			}
		}
	}
}

// MonitorBounds 返回 MyGo 的 Windows 显示器 ID 对应的物理像素边界。
// 界面只在会话启动或显示器配置改变时读取一次，避免逐帧枚举显示器。
func MonitorBounds(id int64) (x, y, width, height int, ok bool) {
	var info struct {
		Size          uint32
		Monitor, Work [4]int32
		Flags         uint32
	}
	info.Size = uint32(unsafe.Sizeof(info))
	result, _, _ := getMonitorInfo.Call(uintptr(id), uintptr(unsafe.Pointer(&info)))
	if result == 0 {
		return
	}
	x, y = int(info.Monitor[0]), int(info.Monitor[1])
	width, height = int(info.Monitor[2])-x, int(info.Monitor[3])-y
	ok = width > 0 && height > 0
	return
}
