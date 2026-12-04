// Copyright (c) 2026 HalKlein.
// SPDX-License-Identifier: MIT
//
// 作者：HalKlein
// 文件职责：视图渲染、多语言布局和控件状态回归检查。

package app

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/HalKlein/Leafhush/internal/library"
	"github.com/egoist/mygo/ui"
)

// testApp 在独立临时书架中放入公共领域文本样本，避免测试接触用户真实数据。
func testApp(t *testing.T) *App {
	t.Helper()
	store, err := library.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, b := range []library.ImportedBook{{Title: "背影", Author: "朱自清", Format: "EPUB", Text: "我与父亲不相见已二年余了，我最不能忘记的是他的背影。"}, {Title: "浮生六记", Author: "沈复", Format: "EPUB", Text: "余忆童稚时，能张目对日，明察秋毫。"}, {Title: "朝花夕拾", Author: "鲁迅", Format: "TXT", Text: "我家的后面有一个很大的园，相传叫作百草园。"}} {
		if _, _, err = store.Add(b); err != nil {
			t.Fatal(err)
		}
	}
	return New(store)
}

// TestNativeViewsAcrossLanguages 检查八种界面语言下书架和设置页能够构建并显示标题。
func TestNativeViewsAcrossLanguages(t *testing.T) {
	a := testApp(t)
	for _, language := range []string{"zh-CN", "zh-TW", "en", "ja", "ko", "de", "fr", "es"} {
		for _, page := range []string{"library", "settings"} {
			t.Run(language+"/"+page, func(t *testing.T) {
				a.settings.Language = language
				a.page = page
				a.tab = "general"
				tester := ui.NewTester(a.View, 940, 680)
				if _, ok := tester.Find(a.T(map[string]string{"library": "书架", "settings": "阅读设置"}[page])); !ok {
					t.Fatal("page title missing")
				}
			})
		}
	}
}

// TestNativeDialogsAndScreenshots 检查两种主题下的页面和对话框，并按环境变量导出渲染图。
func TestNativeDialogsAndScreenshots(t *testing.T) {
	a := testApp(t)
	for _, dark := range []bool{false, true} {
		if dark {
			a.settings.Theme = "dark"
		} else {
			a.settings.Theme = "light"
		}
		for _, view := range []string{"library", "settings", "about", "import", "edit", "locate"} {
			t.Run(a.settings.Theme+"/"+view, func(t *testing.T) {
				a.modalOpen = false
				a.page = "library"
				if view == "settings" {
					a.page = view
					a.tab = "appearance"
				} else if view != "library" {
					a.modal = view
					a.modalOpen = true
					if view == "edit" {
						book := a.selectedBook()
						a.editTitle = book.Title
						a.editAuthor = book.Author
					}
				}
				tester := ui.NewTester(a.View, 940, 680)
				tester.Frame()
				if dir := os.Getenv("LEAFHUSH_SCREENSHOTS"); dir != "" {
					if err := os.MkdirAll(dir, 0700); err != nil {
						t.Fatal(err)
					}
					f, err := os.Create(filepath.Join(dir, a.settings.Theme+"-"+view+".png"))
					if err != nil {
						t.Fatal(err)
					}
					if err = png.Encode(f, tester.Image()); err != nil {
						t.Fatal(err)
					}
					f.Close()
				}
			})
		}
	}
}

// TestHotkeyCodec 验证默认键码可往返转换，并拒绝不完整或包含多个主键的组合。
func TestHotkeyCodec(t *testing.T) {
	for _, key := range library.DefaultSettings().Hotkeys {
		text := hotkeyString(key)
		round, err := parseHotkey(text)
		if err != nil || round != key {
			t.Fatal(text, round, err)
		}
	}
	if _, err := parseHotkey("B"); err == nil {
		t.Fatal("unmodified key accepted")
	}
	if _, err := parseHotkey("ctrl+a+b"); err == nil {
		t.Fatal("two keys accepted")
	}
}

// TestLibraryLayoutHasVisibleRows 检查书架标题和书籍行的可见几何范围，防止布局塌缩。
func TestLibraryLayoutHasVisibleRows(t *testing.T) {
	a := testApp(t)
	tester := ui.NewTester(a.View, 940, 680)
	button, ok := tester.Find("导入书籍")
	if !ok || button.Y > 130 {
		t.Fatalf("header misplaced: %+v", button)
	}
	book, ok := tester.Find("背影")
	if !ok || book.Y < 150 || book.Y > 300 || book.H < 40 {
		t.Fatalf("book row collapsed: %+v", book)
	}
}

// TestSettingSliderRetainsChangedValue 模拟操作滑块，确认新值跨重绘保留并同步写入配置。
func TestSettingSliderRetainsChangedValue(t *testing.T) {
	a := testApp(t)
	a.page = "settings"
	tester := ui.NewTester(a.View, 940, 680)
	bounds, ok := tester.Find("每行字数")
	if !ok {
		t.Fatal("slider missing")
	}
	tester.ClickAt(bounds.X+200, bounds.Y+bounds.H+26)
	tester.Frame()
	if a.settings.CharactersPerLine == 20 {
		t.Fatal("slider change was lost between frames")
	}
	_, saved := a.store.Snapshot()
	if saved.CharactersPerLine != a.settings.CharactersPerLine {
		t.Fatal("slider value not saved")
	}
}
