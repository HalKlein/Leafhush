// Copyright (c) 2026 HalKlein.
// SPDX-License-Identifier: MIT
//
// 作者：HalKlein
// 文件职责：屏幕取色会话与放大镜视图。

package app

import (
	"context"
	"errors"

	"github.com/HalKlein/Leafhush/internal/platform"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

// startColorPick 隐藏应用窗口后启动后台取色；普通结束恢复界面，老板键取消则保持隐藏。
func (a *App) startColorPick() {
	if a.pickerSession != nil {
		return
	}
	wasReader := a.visible
	a.hideAll()
	ctx, cancel := context.WithCancel(context.Background())
	session := &colorPickSession{ctx: ctx, cancel: cancel, wasReader: wasReader, displays: pickerDisplays()}
	a.pickerSession = session
	if a.picker == nil {
		a.picker = mygo.NewWindow(mygo.WindowOptions{Title: "Leafhush Color", Width: pickerWidth, Height: pickerHeight, Frameless: true, Hidden: true, SkipTaskbar: true, DisableResize: true, DisableShadow: true, AlwaysOnTop: true, Content: ui.View(a.PickerView)})
		platform.NoActivate(a.picker.NativeHandle())
		a.picker.OnClose(func(event *mygo.CloseEvent) {
			if !a.quitting {
				event.PreventDefault()
				a.finishColorPick(a.pickerSession, "", nil, true)
			}
		})
	}
	picker := a.picker
	go func() {
		color, err := platform.PickColor(ctx, func(sample platform.Sample) {
			session.frames.publish(sample, picker.Update, func(latest platform.Sample) {
				if a.pickerSession != session || ctx.Err() != nil {
					return
				}
				a.sample = latest
				point, ok := pickerLocation(session.displays, latest)
				if !ok {
					cursor := mygo.Screen.CursorScreenPoint()
					point = pickerPosition(cursor, mygo.Screen.DisplayNearestPoint(cursor).WorkArea)
				}
				if !session.positioned || point != session.position {
					picker.SetPosition(point.X, point.Y)
					session.position, session.positioned = point, true
				}
				if !session.shown {
					picker.ShowInactive()
					session.shown = true
				}
			})
		})
		// 先丢弃尚未绘制的旧帧，防止退出后又显示一次放大镜。
		session.frames.close()
		picker.Update(func() { a.finishColorPick(session, color, err, true) })
	}()
}

// finishColorPick 只结束仍然匹配的会话；旧任务的收尾不能隐藏新会话或重新打开书架。
// 普通取消恢复原界面，老板键或退出程序传入 restore=false，保持所有窗口隐藏。
func (a *App) finishColorPick(session *colorPickSession, color string, err error, restore bool) {
	if session == nil || a.pickerSession != session {
		return
	}
	a.pickerSession = nil
	session.frames.close()
	session.cancel()
	if a.picker != nil {
		a.picker.Hide()
	}
	if !restore || a.quitting {
		return
	}
	if err != nil && !errors.Is(err, context.Canceled) {
		a.fail(err)
	} else if color != "" {
		a.settings.TextColor = color
		a.controls.Color = ui.Hex(color)
		a.saveSettings()
	}
	a.showMain()
	if session.wasReader {
		a.visible = true
		a.strip.ShowInactive()
		a.scheduleAuto()
	}
	a.invalidate()
}

// PickerView 绘制内存中的 9×9 像素放大镜，标出中心像素并展示十六进制颜色。
func (a *App) PickerView(c *ui.Context) {
	c.SetTheme(theme.Default().Theme(a.settings.Theme == "dark"))
	tk := theme.TokensOf(c)
	ui.Column(c).Fill().Padding(12).Gap(8).Background(tk.BgElevated).Border(1, tk.BorderSecondary).Radius(9).Children(func() {
		ui.Box(c).Size(144, 144).AlignSelf(ui.Center).Draw(func(p *ui.Painter, b ui.Rect) {
			size := b.W / 9
			for i, value := range a.sample.Pixels {
				color := ui.RGB(uint8(value&255), uint8((value>>8)&255), uint8((value>>16)&255))
				p.Fill(ui.Rect{X: b.X + float32(i%9)*size, Y: b.Y + float32(i/9)*size, W: size, H: size}, color, 0)
			}
		}).Children(func() { ui.Box(c).Absolute().Left(64).Top(64).Size(16, 16).Border(1, tk.Primary) })
		ui.Text(c, a.sample.Color).FontSize(12)
		ui.Text(c, a.T("单击取色，Esc / 右键取消")).FontSize(10).LineHeight(1.4).MaxLines(2).TextColor(tk.TextDescription)
	})
}
