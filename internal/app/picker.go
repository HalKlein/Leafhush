// Copyright (c) 2026 HalKlein.
// SPDX-License-Identifier: MIT
//
// 作者：HalKlein
// 文件职责：屏幕取色会话与放大镜视图。

package app

import (
	"context"

	"github.com/HalKlein/Leafhush/internal/platform"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

// startColorPick 隐藏应用窗口后启动后台取色；普通结束恢复界面，老板键取消则保持隐藏。
func (a *App) startColorPick() {
	wasReader := a.visible
	a.hideAll()
	ctx, cancel := context.WithCancel(context.Background())
	a.pickerCancel = cancel
	if a.picker == nil {
		a.picker = mygo.NewWindow(mygo.WindowOptions{Title: "Leafhush Color", Width: 180, Height: 205, Frameless: true, Hidden: true, SkipTaskbar: true, DisableResize: true, AlwaysOnTop: true, Content: ui.View(a.PickerView)})
		platform.NoActivate(a.picker.NativeHandle())
	}
	go func() {
		color, err := platform.PickColor(ctx, func(sample platform.Sample) {
			a.main.Update(func() {
				if ctx.Err() != nil {
					return
				}
				a.sample = sample
				point := mygo.Screen.CursorScreenPoint()
				area := mygo.Screen.DisplayNearestPoint(point).WorkArea
				a.picker.SetPosition(max(area.X, min(point.X+24, area.X+area.Width-180)), max(area.Y, min(point.Y+24, area.Y+area.Height-205)))
				a.picker.ShowInactive()
				a.picker.Invalidate()
			})
		})
		a.main.Update(func() {
			a.picker.Hide()
			if ctx.Err() != nil {
				// hideAll 取消取色时不能在异步收尾阶段重新显示窗口。
				return
			}
			a.pickerCancel = nil
			if err != nil {
				a.fail(err)
			} else if color != "" {
				a.settings.TextColor = color
				a.controls.Color = ui.Hex(color)
				a.saveSettings()
			}
			a.showMain()
			if wasReader {
				a.visible = true
				a.strip.ShowInactive()
				a.scheduleAuto()
			}
			a.invalidate()
		})
	}()
}

// PickerView 绘制内存中的 9×9 像素放大镜，标出中心像素并展示十六进制颜色。
func (a *App) PickerView(c *ui.Context) {
	c.SetTheme(theme.Default().Theme(a.settings.Theme == "dark"))
	tk := theme.TokensOf(c)
	ui.Column(c).Fill().Padding(14).Gap(10).Background(tk.BgElevated).Border(1, tk.BorderSecondary).Radius(9).Children(func() {
		ui.Box(c).Size(144, 144).Draw(func(p *ui.Painter, b ui.Rect) {
			size := b.W / 9
			for i, value := range a.sample.Pixels {
				color := ui.RGB(uint8(value&255), uint8((value>>8)&255), uint8((value>>16)&255))
				p.Fill(ui.Rect{X: b.X + float32(i%9)*size, Y: b.Y + float32(i/9)*size, W: size, H: size}, color, 0)
			}
		}).Children(func() { ui.Box(c).Absolute().Left(64).Top(64).Size(16, 16).Border(1, tk.Primary) })
		ui.Text(c, a.sample.Color).FontSize(12)
		ui.Text(c, a.T("单击取色，Esc / 右键取消")).FontSize(10).TextColor(tk.TextDescription)
	})
}
