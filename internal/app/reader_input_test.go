// Copyright (c) 2026 HalKlein.
// SPDX-License-Identifier: MIT
//
// 作者：HalKlein
// 文件职责：阅读条拖动及交互边界回归检查。

package app

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"testing"
)

// TestReaderDragFollowsScreenPointerAndStopsOnRelease 验证拖动锚点不随窗口移动漂移，松开后停止跟随。
func TestReaderDragFollowsScreenPointerAndStopsOnRelease(t *testing.T) {
	var drag readerDrag
	origin := mygo.Point{X: 180, Y: 80}
	drag.input(ui.InputEvent{Kind: ui.InputPointerDown, Button: 0, Clicks: 1}, false, mygo.Point{X: 200, Y: 90}, origin)
	position, move, hide := drag.input(ui.InputEvent{Kind: ui.InputPointerMove, Button: 0}, false, mygo.Point{X: 320, Y: 150}, origin)
	if !move || hide || position != (mygo.Point{X: 300, Y: 140}) {
		t.Fatal(position, move, hide)
	}
	// 原生窗口已经移动，局部坐标随之改变，屏幕坐标锚点仍须保持不变。
	position, move, _ = drag.input(ui.InputEvent{Kind: ui.InputPointerMove, Button: 0}, false, mygo.Point{X: 350, Y: 160}, position)
	if !move || position != (mygo.Point{X: 330, Y: 150}) {
		t.Fatal(position, move)
	}
	drag.input(ui.InputEvent{Kind: ui.InputPointerUp, Button: 0}, false, mygo.Point{}, position)
	if _, move, _ = drag.input(ui.InputEvent{Kind: ui.InputPointerMove, Button: 0}, false, mygo.Point{X: 400, Y: 200}, position); move || drag.active {
		t.Fatal("drag continued after release")
	}
}

// TestReaderDragLockDoubleClickAndCancellation 覆盖位置锁定、双击、右键、轻微抖动和系统取消。
func TestReaderDragLockDoubleClickAndCancellation(t *testing.T) {
	var drag readerDrag
	origin := mygo.Point{X: 180, Y: 80}
	drag.input(ui.InputEvent{Kind: ui.InputPointerDown, Button: 0, Clicks: 1}, true, mygo.Point{}, origin)
	if _, move, _ := drag.input(ui.InputEvent{Kind: ui.InputPointerMove, Button: 0}, true, mygo.Point{X: 80}, origin); move {
		t.Fatal("locked reader moved")
	}
	for _, locked := range []bool{false, true} {
		_, move, hide := drag.input(ui.InputEvent{Kind: ui.InputPointerDown, Button: 0, Clicks: 2}, locked, mygo.Point{}, origin)
		if !hide || move || drag.active {
			t.Fatal("double click must hide without dragging")
		}
	}
	if _, _, hide := drag.input(ui.InputEvent{Kind: ui.InputPointerDown, Button: 1, Clicks: 2}, false, mygo.Point{}, origin); hide || drag.active {
		t.Fatal("right click handled as drag")
	}
	drag.input(ui.InputEvent{Kind: ui.InputPointerDown, Button: 0, Clicks: 1}, false, mygo.Point{}, origin)
	if _, move, _ := drag.input(ui.InputEvent{Kind: ui.InputPointerMove, Button: 0}, false, mygo.Point{X: 1, Y: 1}, origin); move {
		t.Fatal("click jitter moved reader")
	}
	drag.input(ui.InputEvent{Kind: ui.InputPointerMove, Button: 0}, false, mygo.Point{X: 20, Y: 30}, origin)
	position, move, _ := drag.input(ui.InputEvent{Kind: ui.InputPointerUp, Button: 0, Canceled: true}, false, mygo.Point{}, origin)
	if !move || position != origin || drag.active {
		t.Fatal("canceled drag did not restore origin")
	}
}
