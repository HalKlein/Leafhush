// Copyright (c) 2026 HalKlein.
// SPDX-License-Identifier: MIT
//
// 作者：HalKlein
// 文件职责：取色帧合并、取消会话及多屏定位回归检查。

package app

import (
	"context"
	"github.com/HalKlein/Leafhush/internal/platform"
	"github.com/egoist/mygo"
	"sync"
	"testing"
)

// TestPickerFramesCoalesce 确认界面忙碌时始终只排入一帧，执行时取得最新采样。
func TestPickerFramesCoalesce(t *testing.T) {
	var frames pickerFrames
	var mu sync.Mutex
	var queued []func()
	post := func(fn func()) { mu.Lock(); queued = append(queued, fn); mu.Unlock() }
	var shown []platform.Sample
	apply := func(sample platform.Sample) { shown = append(shown, sample) }
	var workers sync.WaitGroup
	for i := 0; i < 8; i++ {
		workers.Add(1)
		go func(i int) {
			defer workers.Done()
			for j := 0; j < 100; j++ {
				frames.publish(platform.Sample{X: i*100 + j}, post, apply)
			}
		}(i)
	}
	workers.Wait()
	latest := platform.Sample{X: 9999, Color: "#123456"}
	frames.publish(latest, post, apply)
	if len(queued) != 1 {
		t.Fatalf("queued %d callbacks for one blocked UI", len(queued))
	}
	queued[0]()
	if len(shown) != 1 || shown[0] != latest {
		t.Fatal("did not present the newest sample", shown)
	}
	frames.publish(latest, post, apply)
	if len(queued) != 1 {
		t.Fatal("unchanged sample queued another frame")
	}
	frames.publish(platform.Sample{X: 10000}, post, apply)
	if len(queued) != 2 {
		t.Fatal("next changed sample was lost")
	}
	frames.close()
	queued[1]()
	frames.publish(platform.Sample{X: 10001}, post, apply)
	if len(shown) != 1 || len(queued) != 2 {
		t.Fatal("closed session presented or queued another frame")
	}
}

// TestPickerStaleCompletion 确认已取消的旧任务不能结束新取色，老板键取消也不修改配置。
func TestPickerStaleCompletion(t *testing.T) {
	a := testApp(t)
	original := a.settings.TextColor
	oldCtx, oldCancel := context.WithCancel(context.Background())
	defer oldCancel()
	newCtx, newCancel := context.WithCancel(context.Background())
	defer newCancel()
	old := &colorPickSession{ctx: oldCtx, cancel: oldCancel}
	current := &colorPickSession{ctx: newCtx, cancel: newCancel}
	a.pickerSession = current
	a.finishColorPick(old, "#ff0000", nil, true)
	if a.pickerSession != current || newCtx.Err() != nil || a.settings.TextColor != original {
		t.Fatal("old completion affected new session")
	}
	a.finishColorPick(current, "#ff0000", nil, false)
	if a.pickerSession != nil || newCtx.Err() != context.Canceled || a.settings.TextColor != original {
		t.Fatal("boss cancellation did not keep state")
	}
	a.finishColorPick(current, "#ff0000", nil, true)
	if a.settings.TextColor != original {
		t.Fatal("duplicate completion changed state")
	}
}

// TestPickerPositionEdges 检查放大镜不越过工作区边缘，也不遮住鼠标附近的采样区域。
func TestPickerPositionEdges(t *testing.T) {
	for _, area := range []mygo.Rectangle{{Width: 1920, Height: 1040}, {X: -1280, Y: -200, Width: 1280, Height: 1000}} {
		for _, point := range []mygo.Point{{X: area.X, Y: area.Y}, {X: area.X + area.Width - 1, Y: area.Y}, {X: area.X, Y: area.Y + area.Height - 1}, {X: area.X + area.Width - 1, Y: area.Y + area.Height - 1}, {X: area.X + area.Width/2, Y: area.Y + area.Height/2}} {
			p := pickerPosition(point, area)
			if p.X < area.X || p.Y < area.Y || p.X+pickerWidth > area.X+area.Width || p.Y+pickerHeight > area.Y+area.Height {
				t.Fatalf("out of bounds: %v in %v", p, area)
			}
			if point.X+4 >= p.X && point.X-4 < p.X+pickerWidth && point.Y+4 >= p.Y && point.Y-4 < p.Y+pickerHeight {
				t.Fatalf("magnifier covers sampled pixels at %v", point)
			}
		}
	}
}

// TestPickerMixedDPI 确认跨越不同缩放比例的屏幕时，物理坐标正确转换为窗口坐标。
func TestPickerMixedDPI(t *testing.T) {
	displays := []pickerDisplay{
		{pixels: mygo.Rectangle{Width: 1920, Height: 1080}, logical: mygo.Rectangle{Width: 1920, Height: 1080}, work: mygo.Rectangle{Width: 1920, Height: 1040}, scale: 1},
		{pixels: mygo.Rectangle{X: 1920, Width: 2560, Height: 1440}, logical: mygo.Rectangle{X: 1920, Width: 1280, Height: 720}, work: mygo.Rectangle{X: 1920, Width: 1280, Height: 680}, scale: 2},
	}
	if p, ok := pickerLocation(displays, platform.Sample{X: 2600, Y: 700}); !ok || p != (mygo.Point{X: 2284, Y: 374}) {
		t.Fatal("mixed DPI placement", p, ok)
	}
	if _, ok := pickerLocation(nil, platform.Sample{}); ok {
		t.Fatal("missing displays did not request fallback")
	}
}
