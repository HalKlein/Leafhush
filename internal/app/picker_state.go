// Copyright (c) 2026 HalKlein.
// SPDX-License-Identifier: MIT
//
// 作者：HalKlein
// 文件职责：取色会话、预览更新合并和多显示器定位。

package app

import (
	"context"
	"github.com/HalKlein/Leafhush/internal/platform"
	"github.com/egoist/mygo"
	"math"
	"sync"
)

const pickerWidth, pickerHeight = 180, 240

// pickerFrames 只保留最新采样，最多排入一个待执行的预览回调，避免主线程堆积旧帧。
type pickerFrames struct {
	mu                    sync.Mutex
	latest                platform.Sample
	have, pending, closed bool
}

func (q *pickerFrames) publish(sample platform.Sample, post func(func()), apply func(platform.Sample)) {
	q.mu.Lock()
	if q.closed || q.have && q.latest == sample {
		q.mu.Unlock()
		return
	}
	q.latest, q.have = sample, true
	if q.pending {
		q.mu.Unlock()
		return
	}
	q.pending = true
	q.mu.Unlock()
	post(func() {
		q.mu.Lock()
		latest, closed := q.latest, q.closed
		q.pending = false
		q.mu.Unlock()
		if !closed {
			apply(latest)
		}
	})
}

func (q *pickerFrames) close() { q.mu.Lock(); q.closed = true; q.mu.Unlock() }

// colorPickSession 的几何和显示状态仅在主线程使用；ctx 与 frames 可由采样线程访问。
type colorPickSession struct {
	ctx               context.Context
	cancel            context.CancelFunc
	frames            pickerFrames
	wasReader         bool
	displays          []pickerDisplay
	shown, positioned bool
	position          mygo.Point
}

type pickerDisplay struct {
	pixels  mygo.Rectangle
	logical mygo.Rectangle
	work    mygo.Rectangle
	scale   float64
}

func pickerDisplays() []pickerDisplay {
	var displays []pickerDisplay
	for _, d := range mygo.Screen.Displays() {
		x, y, w, h, ok := platform.MonitorBounds(d.ID)
		if ok && d.ScaleFactor > 0 {
			displays = append(displays, pickerDisplay{mygo.Rectangle{X: x, Y: y, Width: w, Height: h}, d.Bounds, d.WorkArea, d.ScaleFactor})
		}
	}
	return displays
}

// pickerLocation 使用会话内的显示器快照转换物理像素，避免每帧重新枚举所有显示器。
func pickerLocation(displays []pickerDisplay, sample platform.Sample) (mygo.Point, bool) {
	if len(displays) == 0 {
		return mygo.Point{}, false
	}
	best, distance := displays[0], math.Inf(1)
	for _, d := range displays {
		r := d.pixels
		dx := max(r.X-sample.X, 0, sample.X-(r.X+r.Width-1))
		dy := max(r.Y-sample.Y, 0, sample.Y-(r.Y+r.Height-1))
		value := float64(dx)*float64(dx) + float64(dy)*float64(dy)
		if value < distance {
			best, distance = d, value
		}
	}
	point := mygo.Point{X: best.logical.X + int(math.Floor(float64(sample.X-best.pixels.X)/best.scale)), Y: best.logical.Y + int(math.Floor(float64(sample.Y-best.pixels.Y)/best.scale))}
	return pickerPosition(point, best.work), true
}

// pickerPosition 在边缘改为放在鼠标左侧或上方，避免放大镜遮住正在取色的像素。
func pickerPosition(point mygo.Point, area mygo.Rectangle) mygo.Point {
	const gap = 24
	x, y := point.X+gap, point.Y+gap
	if x+pickerWidth > area.X+area.Width {
		x = point.X - gap - pickerWidth
	}
	if y+pickerHeight > area.Y+area.Height {
		y = point.Y - gap - pickerHeight
	}
	return mygo.Point{X: max(area.X, min(x, area.X+area.Width-pickerWidth)), Y: max(area.Y, min(y, area.Y+area.Height-pickerHeight))}
}
