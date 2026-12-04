// Copyright (c) 2026 HalKlein.
// SPDX-License-Identifier: MIT
//
// 作者：HalKlein
// 文件职责：阅读条拖动、双击隐藏和滚轮事件协调。

package app

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// readerDrag 保存一次左键手势的锚点，始终使用屏幕坐标，避免窗口移动改变局部坐标。
// 当前 MyGo 的 DragWindow 会排除可点击元素，无法与同一区域的 DoubleClicked 混用，
// 因此拖动与双击均由这一状态统一协调。
type readerDrag struct {
	active, moved   bool
	pointer, origin mygo.Point
}

// input 根据按下时的鼠标和窗口位置计算目标坐标；未超过 3 DIP 阈值时视为点击抖动。
// 双击优先隐藏，锁定时禁止开始拖动，系统取消已移动的拖动时返回起始位置。
func (d *readerDrag) input(event ui.InputEvent, locked bool, pointer, origin mygo.Point) (position mygo.Point, move, hide bool) {
	switch event.Kind {
	case ui.InputPointerDown:
		if event.Button != 0 {
			return
		}
		d.active, d.moved = false, false
		if event.Clicks == 2 {
			hide = true
			return
		}
		if !locked {
			d.active = true
			d.pointer, d.origin = pointer, origin
		}
	case ui.InputPointerMove:
		if d.active && !locked {
			dx, dy := pointer.X-d.pointer.X, pointer.Y-d.pointer.Y
			if dx*dx+dy*dy >= 9 {
				d.moved = true
			}
			if d.moved {
				position = mygo.Point{X: d.origin.X + dx, Y: d.origin.Y + dy}
				move = true
			}
		}
	case ui.InputPointerUp:
		if event.Button != 0 {
			return
		}
		if d.active && d.moved && event.Canceled {
			position, move = d.origin, true
		}
		d.active, d.moved = false, false
	}
	return
}

// readerScrollInput 供文字区与外层区域复用滚轮处理，避免拖动处理截断翻页事件。
func (a *App) readerScrollInput(event ui.InputEvent) bool {
	if event.Kind != ui.InputScroll || event.DY == 0 {
		return false
	}
	a.readerScroll(event.DY)
	return true
}

// readerTextInput 只接管左键手势，右键继续交给菜单；松开左键后保存最终窗口位置。
func (a *App) readerTextInput(event ui.InputEvent) bool {
	if a.readerScrollInput(event) {
		return true
	}
	if a.strip == nil {
		return false
	}
	if event.Kind != ui.InputPointerDown && event.Kind != ui.InputPointerMove && event.Kind != ui.InputPointerUp {
		return false
	}
	if event.Button != 0 {
		return false
	} // 右键由上下文菜单处理，不进入左键手势状态。
	x, y := a.strip.Position()
	position, move, hide := a.readerDrag.input(event, a.settings.Locked, mygo.Screen.CursorScreenPoint(), mygo.Point{X: x, Y: y})
	if hide {
		a.hideAll()
		return true
	}
	if move {
		a.strip.SetPosition(position.X, position.Y)
	}
	if event.Kind == ui.InputPointerUp {
		x, y = a.strip.Position()
		a.settings.ReaderX, a.settings.ReaderY = x, y
		a.saveSettings()
	}
	return true
}
