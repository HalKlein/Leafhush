// Copyright (c) 2026 HalKlein.
// SPDX-License-Identifier: MIT
//
// 作者：HalKlein
// 文件职责：快捷键编解码、冲突恢复和录入草稿。

package app

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/HalKlein/Leafhush/internal/library"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/display"
	"github.com/lobehub/lobe-mygo/pkg/field"
)

var hotkeyOrder = []string{"previous", "next", "boss", "library", "auto"}
var hotkeyLabels = map[string]string{"previous": "上一段", "next": "下一段", "boss": "老板键", "library": "打开书架", "auto": "自动阅读"}
var namedKeys = map[uint32]string{0x21: "PageUp", 0x22: "PageDown", 0x24: "Home", 0x23: "End", 0x25: "Left", 0x26: "Up", 0x27: "Right", 0x28: "Down", 0x20: "Space", 0x0d: "Enter", 0x09: "Tab", 0x2d: "Insert", 0x2e: "Delete", 0x1b: "Escape"}

// hotkeyString 将持久化键码转换为 MyGo 可注册、控件可展示的组合键文本。
func hotkeyString(h library.Hotkey) string {
	parts := []string{}
	if h.Modifiers&2 != 0 {
		parts = append(parts, "Ctrl")
	}
	if h.Modifiers&1 != 0 {
		parts = append(parts, "Alt")
	}
	if h.Modifiers&4 != 0 {
		parts = append(parts, "Shift")
	}
	if h.Modifiers&8 != 0 {
		parts = append(parts, "Super")
	}
	key := namedKeys[h.Key]
	if key == "" {
		switch {
		case h.Key >= 0x30 && h.Key <= 0x5a:
			key = string(rune(h.Key))
		case h.Key >= 0x70 && h.Key <= 0x87:
			key = fmt.Sprintf("F%d", h.Key-0x70+1)
		}
	}
	parts = append(parts, key)
	return strings.Join(parts, "+")
}

// parseHotkey 校验修饰键与单个主键，拒绝无修饰键、未知键及多个主键。
func parseHotkey(text string) (library.Hotkey, error) {
	var h library.Hotkey
	parts := strings.Split(strings.ToLower(text), "+")
	for _, part := range parts {
		part = strings.ReplaceAll(strings.TrimSpace(part), " ", "")
		switch part {
		case "ctrl", "control", "mod":
			h.Modifiers |= 2
		case "alt", "option":
			h.Modifiers |= 1
		case "shift":
			h.Modifiers |= 4
		case "super", "meta", "win", "cmd":
			h.Modifiers |= 8
		default:
			if h.Key != 0 {
				return h, errors.New("multiple non-modifier keys")
			}
			for key, name := range namedKeys {
				if strings.ToLower(name) == part {
					h.Key = key
				}
			}
			if h.Key == 0 && len(part) == 1 && ((part[0] >= 'a' && part[0] <= 'z') || (part[0] >= '0' && part[0] <= '9')) {
				h.Key = uint32(strings.ToUpper(part)[0])
			}
			if h.Key == 0 && strings.HasPrefix(part, "f") {
				n, err := strconv.Atoi(part[1:])
				if err == nil && n >= 1 && n <= 24 {
					h.Key = uint32(0x70 + n - 1)
				}
			}
			if h.Key == 0 {
				return h, errors.New("unsupported shortcut key")
			}
		}
	}
	if h.Modifiers == 0 || h.Key == 0 {
		return h, errors.New("shortcut needs a modifier and a key")
	}
	return h, nil
}

// resetHotkeyDraft 为每项录入创建独立的持久字符串，保留控件跨帧编辑的结果。
func (a *App) resetHotkeyDraft() {
	a.hotkeyDraft = map[string]*string{}
	for _, name := range hotkeyOrder {
		value := hotkeyString(a.settings.Hotkeys[name])
		a.hotkeyDraft[name] = &value
	}
}
func (a *App) hotkeyAction(name string) {
	switch name {
	case "previous":
		a.turn(-1)
	case "next":
		a.turn(1)
	case "boss":
		a.boss()
	case "library":
		a.showMain()
	case "auto":
		a.toggleAuto()
	}
}

// bindHotkeys 先检查内部重复，再注册新组合；注册失败时尝试恢复之前成功的组合。
func (a *App) bindHotkeys(bindings map[string]library.Hotkey) error {
	seen := map[string]bool{}
	for _, name := range hotkeyOrder {
		acc := hotkeyString(bindings[name])
		if seen[acc] {
			return errors.New(a.T("快捷键重复，请更换组合键"))
		}
		seen[acc] = true
	}
	old := a.registered
	// 系统注册不是原子操作；先记住有效组合，任一新组合失败时尽量恢复它们。
	mygo.GlobalShortcut.UnregisterAll()
	next := map[string]string{}
	for _, name := range hotkeyOrder {
		acc := hotkeyString(bindings[name])
		name := name
		if err := mygo.GlobalShortcut.Register(acc, func() { a.hotkeyAction(name) }); err != nil {
			mygo.GlobalShortcut.UnregisterAll()
			a.registered = map[string]string{}
			for oldName, oldAcc := range old {
				oldName := oldName
				if e := mygo.GlobalShortcut.Register(oldAcc, func() { a.hotkeyAction(oldName) }); e == nil {
					a.registered[oldName] = oldAcc
				}
			}
			return fmt.Errorf("%s: %w", acc, err)
		}
		next[name] = acc
	}
	a.registered = next
	return nil
}

// hotkeyFields 在录入控件获得焦点时暂停全局注册，防止录入操作直接触发旧快捷键。
func (a *App) hotkeyFields(c *ui.Context) {
	focused := false
	a.muted(c, a.T("点击键框后按下新组合键，保存后生效。"))
	for _, name := range hotkeyOrder {
		value := a.hotkeyDraft[name]
		ui.Row(c.Key(name)).Gap(12).AlignItems(ui.Center).Children(func() {
			ui.Text(c, a.T(hotkeyLabels[name])).Width(90).FontSize(12)
			ui.Column(c).Grow(1).Children(func() {
				control := field.HotkeyInput(c, value, field.HotkeyInputProps{Platform: display.HotkeyOther, Placeholder: a.T("按下组合键"), ResetValue: hotkeyString(library.DefaultSettings().Hotkeys[name])})
				focused = control.Focused() || focused
			})
		})
	}
	if focused && !a.recordingHotkeys && a.main != nil {
		mygo.GlobalShortcut.UnregisterAll()
		a.recordingHotkeys = true
	}
	if !focused && a.recordingHotkeys {
		a.recordingHotkeys = false
		if err := a.bindHotkeys(a.settings.Hotkeys); err != nil {
			a.fail(err)
		}
	}
	if a.button(c, "保存快捷键", action.Primary).Clicked() {
		next := map[string]library.Hotkey{}
		for _, name := range hotkeyOrder {
			h, err := parseHotkey(*a.hotkeyDraft[name])
			if err != nil {
				a.fail(err)
				return
			}
			next[name] = h
		}
		if err := a.bindHotkeys(next); err != nil {
			a.fail(err)
			return
		}
		a.settings.Hotkeys = next
		a.saveSettings()
		a.notify(a.T("快捷键已保存"))
	}
}
