// Copyright (c) 2026 HalKlein.
// SPDX-License-Identifier: MIT
//
// 作者：HalKlein
// 文件职责：实际原生窗口的开发验证流程。

package app

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"time"

	"github.com/egoist/mygo"
)

// Smoke 在隔离书架中验证真实原生窗口的显示、透明度、自动阅读和进度行为。
// 仅由 cmd/smoke 使用，正式应用不会链接这条验证路径；finished 在主线程调用。
func (a *App) Smoke(output string, finished func(error)) {
	go func() {
		report := map[string]bool{}
		onUI := func(fn func()) { done := make(chan struct{}); a.main.Update(func() { fn(); close(done) }); <-done }
		capture := func(name string, w *mygo.Window) error {
			// 先生成首帧，再等待入场动画结束，避免把对话框的中间透明状态当作最终画面。
			if _, err := w.CapturePage(); err != nil {
				return err
			}
			time.Sleep(450 * time.Millisecond)
			data, err := w.CapturePage()
			if err != nil {
				return err
			}
			return os.WriteFile(filepath.Join(output, name+".png"), data, 0600)
		}
		var finalErr error
		defer func() {
			data, _ := json.MarshalIndent(report, "", "  ")
			os.WriteFile(filepath.Join(output, "report.json"), data, 0600)
			onUI(func() { finished(finalErr); mygo.App.Quit() })
		}()
		if err := os.MkdirAll(output, 0700); err != nil {
			finalErr = err
			return
		}
		if err := capture("library-light", a.main); err != nil {
			finalErr = err
			return
		}
		onUI(func() {
			a.startReading(a.selected, -1)
			report["start_hides_main"] = !a.main.IsVisible()
			report["reader_visible"] = a.strip.IsVisible()
		})
		if err := capture("reader-transparent", a.strip); err != nil {
			finalErr = err
			return
		}
		data, _ := os.ReadFile(filepath.Join(output, "reader-transparent.png"))
		im, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			finalErr = err
			return
		}
		_, _, _, alpha := im.At(0, 0).RGBA()
		report["reader_background_transparent"] = alpha == 0
		var position int
		onUI(func() {
			a.turn(1)
			position = a.engine.Pages[a.pageIndex].Start
			a.hideAll()
			a.turn(1)
			report["hidden_does_not_turn"] = a.engine.Pages[a.pageIndex].Start == position
			a.boss()
			report["boss_restores_reader"] = a.visible && a.strip.IsVisible()
			a.settings.AutoRead = true
			a.settings.AutoSpeed = 30
			a.scheduleAuto()
		})
		time.Sleep(900 * time.Millisecond)
		onUI(func() {
			report["auto_read_advances"] = a.engine.Pages[a.pageIndex].Start > position
			a.hideAll()
			position = a.engine.Pages[a.pageIndex].Start
		})
		time.Sleep(850 * time.Millisecond)
		onUI(func() {
			report["hidden_pauses_auto"] = a.engine.Pages[a.pageIndex].Start == position
			a.settings.AutoRead = false
			a.settings.AutoHideMain = false
			a.showMain()
			a.startReading(a.active, -1)
			report["optional_main_visible"] = a.main.IsVisible() && a.strip.IsVisible()
			a.settings.CharactersPerLine = 40
			a.reflow()
			page := a.engine.Pages[a.pageIndex]
			report["reflow_keeps_position"] = page.Start <= position && page.End > position
			a.syncControls()
			a.settings.Theme = "dark"
			a.page = "settings"
			a.invalidate()
		})
		if err := capture("settings-dark", a.main); err != nil {
			finalErr = err
			return
		}
		onUI(func() { a.openModal("about") })
		if err := capture("about-dark", a.main); err != nil {
			finalErr = err
			return
		}
		onUI(func() { report["global_shortcuts_registered"] = len(a.registered) == 5 })
		// 取色退出需要跨越后台采样、主线程预览和窗口恢复，单独验证这些阶段的协作。
		var pickerSession *colorPickSession
		var originalColor string
		onUI(func() {
			a.modalOpen = false
			originalColor = a.settings.TextColor
			a.startColorPick()
			pickerSession = a.pickerSession
			report["picker_hides_main"] = !a.main.IsVisible()
		})
		time.Sleep(250 * time.Millisecond)
		onUI(func() {
			report["picker_previews_visible"] = a.pickerSession == pickerSession && pickerSession != nil && a.picker.IsVisible() && a.sample.Color != ""
			a.finishColorPick(pickerSession, "", nil, true)
			report["picker_cancel_restores_windows"] = a.pickerSession == nil && !a.picker.IsVisible() && a.main.IsVisible() && a.visible
			report["picker_cancel_preserves_color"] = a.settings.TextColor == originalColor
			a.startColorPick()
			a.hideAll()
		})
		time.Sleep(120 * time.Millisecond)
		onUI(func() {
			report["picker_boss_stays_hidden"] = a.pickerSession == nil && !a.main.IsVisible() && !a.picker.IsVisible() && !a.strip.IsVisible()
		})
		for name, passed := range report {
			if !passed {
				finalErr = fmt.Errorf("native smoke check failed: %s", name)
				return
			}
		}
	}()
}
