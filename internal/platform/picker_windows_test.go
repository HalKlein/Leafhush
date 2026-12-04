//go:build windows

// Copyright (c) 2026 HalKlein.
// SPDX-License-Identifier: MIT
//
// 作者：HalKlein
// 文件职责：原生采样、短按 Esc 消息和资源回收验证。

package platform

import (
	"context"
	"os"
	"runtime"
	"sync"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

func nativePickerTest(t *testing.T) {
	t.Helper()
	if os.Getenv("LEAFHUSH_NATIVE_PICKER") != "1" {
		t.Skip("set LEAFHUSH_NATIVE_PICKER=1 for native desktop sampling checks")
	}
}

// TestNativeCaptureColors 使用离屏 DIB 图案验证整块复制后的每个像素及中心颜色。
func TestNativeCaptureColors(t *testing.T) {
	nativePickerTest(t)
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	source, err := newPixelCapture()
	if err != nil {
		t.Fatal(err)
	}
	defer source.close()
	target, err := newPixelCapture()
	if err != nil {
		t.Fatal(err)
	}
	defer target.close()
	values := unsafe.Slice((*uint32)(source.bits), 81)
	for i := range values {
		values[i] = uint32(i) * 0x010203 & 0xffffff
	}
	sample, err := target.readFrom(source.memory, 4, 4)
	if err != nil {
		t.Fatal(err)
	}
	for i, pixel := range sample.Pixels {
		if pixel != dibToColorRef(values[i]) {
			t.Fatalf("pixel %d differs", i)
		}
	}
	if sample.Color != "#285078" {
		t.Fatal("wrong center color", sample.Color)
	}
}

// TestNativeQueuedEscape 将一次热键消息排入采样线程，确认即使预览回调阻塞也不会丢失取消。
// 此测试不注入系统键盘输入，也不保存屏幕像素。
func TestNativeQueuedEscape(t *testing.T) {
	nativePickerTest(t)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	tid := make(chan uintptr, 1)
	unblock := make(chan struct{})
	var once sync.Once
	defer once.Do(func() { close(unblock) })
	type result struct {
		color string
		err   error
	}
	finished := make(chan result, 1)
	go func() {
		first := true
		color, err := PickColor(ctx, func(Sample) {
			if first {
				first = false
				id, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("GetCurrentThreadId").Call()
				tid <- id
				select {
				case <-unblock:
				case <-ctx.Done():
				}
			}
		})
		finished <- result{color, err}
	}()
	var id uintptr
	select {
	case id = <-tid:
	case r := <-finished:
		t.Fatalf("picker ended before first sample: %v", r.err)
	case <-ctx.Done():
		t.Fatal("picker did not start")
	}
	if ok, _, err := user32.NewProc("PostThreadMessageW").Call(id, 0x0312, pickerEscapeID, 0); ok == 0 {
		t.Fatal("queue Escape", err)
	}
	once.Do(func() { close(unblock) })
	select {
	case r := <-finished:
		if r.err != nil || r.color != "" {
			t.Fatal("queued Escape was not treated as cancellation", r.err)
		}
	case <-time.After(750 * time.Millisecond):
		t.Fatal("queued Escape did not stop sampling promptly")
	}
	probePickerEscape(t)
}

func probePickerEscape(t *testing.T) {
	t.Helper()
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if ok, _, err := registerHotKey.Call(0, pickerEscapeID+1, 0x4000, 0x1b); ok == 0 {
		t.Fatal("Escape remained registered after picker stopped", err)
	}
	unregisterHotKey.Call(0, pickerEscapeID+1)
}

// TestNativePickerCancellation 检查连续开始、取消后都释放 Esc，且不会遗留工作线程。
func TestNativePickerCancellation(t *testing.T) {
	nativePickerTest(t)
	for i := 0; i < 3; i++ {
		ctx, cancel := context.WithCancel(context.Background())
		finished := make(chan error, 1)
		go func() { _, err := PickColor(ctx, func(Sample) { cancel() }); finished <- err }()
		select {
		case err := <-finished:
			if err != context.Canceled {
				cancel()
				t.Fatal("wrong cancellation result", err)
			}
		case <-time.After(2 * time.Second):
			cancel()
			t.Fatal("canceled picker did not stop")
		}
		cancel()
		probePickerEscape(t)
	}
}

// TestNativeCaptureResourceCleanup 检查多次创建、释放采样缓冲区后没有遗留 GDI 对象。
func TestNativeCaptureResourceCleanup(t *testing.T) {
	nativePickerTest(t)
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	process, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("GetCurrentProcess").Call()
	resources := user32.NewProc("GetGuiResources")
	warmup, err := newPixelCapture()
	if err != nil {
		t.Fatal(err)
	}
	warmup.close()
	before, _, _ := resources.Call(process, 0)
	for i := 0; i < 20; i++ {
		capture, err := newPixelCapture()
		if err != nil {
			t.Fatal(err)
		}
		capture.close()
	}
	after, _, _ := resources.Call(process, 0)
	if after > before {
		t.Fatalf("GDI resources leaked: %d -> %d", before, after)
	}
}

// BenchmarkNativeScreenSampling 对比旧逐像素采样与整块复制，仅输出时长与分配量。
func BenchmarkNativeScreenSampling(b *testing.B) {
	if os.Getenv("LEAFHUSH_NATIVE_PICKER") != "1" {
		b.Skip("native sampling benchmark")
	}
	b.Run("Legacy81GetPixel", func(b *testing.B) {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		capture, err := newPixelCapture()
		if err != nil {
			b.Fatal(err)
		}
		defer capture.close()
		getPixel := gdi32.NewProc("GetPixel")
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			for y := 0; y < 9; y++ {
				for x := 0; x < 9; x++ {
					getPixel.Call(capture.screen, uintptr(x), uintptr(y))
				}
			}
		}
	})
	b.Run("OneBitBlt", func(b *testing.B) {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		capture, err := newPixelCapture()
		if err != nil {
			b.Fatal(err)
		}
		defer capture.close()
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			if _, err := capture.read(4, 4); err != nil {
				b.Fatal(err)
			}
		}
	})
}
