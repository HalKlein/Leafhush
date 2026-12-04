// Copyright (c) 2026 HalKlein.
// SPDX-License-Identifier: MIT
//
// 作者：HalKlein
// 文件职责：书架、导航和悬浮阅读条的原生视图。

package app

import (
	"fmt"
	"os"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/HalKlein/Leafhush/internal/library"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/display"
	"github.com/lobehub/lobe-mygo/pkg/field"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/overlay"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

// View 构建主窗口界面；离开快捷键录入页时恢复全局快捷键注册。
func (a *App) View(c *ui.Context) {
	if a.recordingHotkeys && (a.page != "settings" || a.tab != "hotkeys") && a.main != nil {
		a.recordingHotkeys = false
		a.fail(a.bindHotkeys(a.settings.Hotkeys))
	}
	c.SetTheme(theme.Default().Theme(a.settings.Theme == "dark"))
	tk := theme.TokensOf(c)
	ui.Column(c).Fill().Background(tk.BgContainer).TextColor(tk.Text).FontSize(13).Children(func() {
		a.titlebar(c)
		ui.Row(c).Grow(1).Basis(0).MinHeight(0).AlignItems(ui.Stretch).Children(func() {
			a.sidebar(c)
			ui.Column(c).Grow(1).Basis(0).MinWidth(0).Padding(25, 28).Gap(20).Children(func() {
				if a.page == "settings" {
					a.settingsView(c)
				} else {
					a.libraryView(c)
				}
			})
		})
		ui.Row(c).Height(32).Shrink(0).PaddingX(16).Border(1, tk.BorderSecondary).BorderWidth(1, 0, 0, 0).AlignItems(ui.Center).Justify(ui.End).Children(func() {
			if a.button(c, "老板键", action.Text).Clicked() {
				a.boss()
			}
			display.Hotkey(c, hotkeyString(a.settings.Hotkeys["boss"]), display.HotkeyProps{Compact: true, Size: theme.Small})
		})
	})
	a.modals(c)
	if a.notice != "" && time.Now().Before(a.noticeUntil) {
		ui.Box(c).Absolute().Bottom(42).Left(75).Right(24).Padding(10, 14).Radius(9).Background(tk.Primary).TextColor(tk.PrimaryForeground).Children(func() { ui.Text(c, a.notice).FontSize(12) })
		c.After(time.Until(a.noticeUntil))
	}
}
func (a *App) button(c *ui.Context, label string, variant action.ButtonVariant) ui.Element {
	return action.Button(c, a.T(label), action.ButtonProps{Variant: variant})
}
func (a *App) muted(c *ui.Context, text string) {
	ui.Text(c, text).FontSize(12).TextColor(theme.TokensOf(c).TextDescription)
}
func (a *App) divider(c *ui.Context) {
	ui.Box(c).FillWidth().Height(1).Background(theme.TokensOf(c).BorderSecondary)
}
func (a *App) iconButton(c *ui.Context, icon *ui.SVG, label string, active bool) ui.Element {
	return action.ActionIcon(c, icon, action.ActionIconProps{Title: a.T(label), Active: active, BlockSize: 38, GlyphSize: 18})
}
func (a *App) titlebar(c *ui.Context) {
	tk := theme.TokensOf(c)
	ui.Row(c).Height(42).Shrink(0).PaddingX(13).AlignItems(ui.Center).Border(1, tk.BorderSecondary).BorderWidth(0, 0, 1, 0).DragWindow().Children(func() {
		ui.Image(c, a.icon).Size(20, 20)
		ui.Text(c, a.T("拾页")).FontSize(12).Margin(0, 0, 0, 7)
		ui.Box(c).Grow(1)
		if a.iconButton(c, lucide.Minus(), "收起到托盘", false).Clicked() && a.main != nil {
			a.main.Hide()
		}
		if a.iconButton(c, lucide.X(), "关闭书架，保留托盘", false).Clicked() && a.main != nil {
			a.main.Hide()
		}
	})
}
func (a *App) sidebar(c *ui.Context) {
	tk := theme.TokensOf(c)
	ui.Column(c).Width(60).Shrink(0).Padding(16, 10).Gap(9).Background(tk.BgLayout).Border(1, tk.BorderSecondary).BorderWidth(0, 1, 0, 0).Children(func() {
		ui.Box(c).Size(38, 38).Margin(0, 0, 16, 0).Children(func() { ui.Image(c, a.icon).Size(38, 38) })
		if a.iconButton(c, lucide.Library(), "书架", a.page == "library").Clicked() {
			a.page = "library"
		}
		if a.iconButton(c, lucide.SlidersHorizontal(), "阅读设置", a.page == "settings").Clicked() {
			a.page = "settings"
		}
		ui.Box(c).Grow(1)
		if a.iconButton(c, lucide.SunMoon(), "切换明暗主题", false).Clicked() {
			if a.settings.Theme == "dark" {
				a.settings.Theme = "light"
			} else {
				a.settings.Theme = "dark"
			}
			a.saveSettings()
			a.invalidate()
		}
		ui.Box(c).Children(func() {
			if a.iconButton(c, lucide.Info(), "关于拾页", false).Clicked() {
				a.openModal("about")
			}
			if a.updateResult.Available {
				ui.Box(c).Absolute().Top(7).Right(7).Size(5, 5).Radius(3).Background(ui.Hex("#7d9587")).IgnoreInput(true)
			}
		})
	})
}

// libraryView 展示可编辑文案、书籍列表及当前选择的详情。
func (a *App) libraryView(c *ui.Context) {
	tk := theme.TokensOf(c)
	ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(12).Children(func() {
		ui.Column(c).Grow(1).MinWidth(0).Gap(5).Children(func() {
			ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
				ui.Text(c, a.T("书架")).FontSize(24).FontWeight(600)
				a.muted(c, fmt.Sprintf("%d %s", len(a.books), a.T("本书")))
			})
			if a.taglineEditing {
				ui.Row(c).Gap(6).Children(func() {
					input := field.Input(c, &a.taglineDraft, field.InputProps{}).Label(a.T("书架文案"))
					save := a.button(c, "保存", action.Primary).Clicked() || input.Submitted()
					if save {
						a.settings.Tagline = strings.TrimSpace(a.taglineDraft)
						a.taglineEditing = false
						a.saveSettings()
					}
					if a.button(c, "取消", action.Text).Clicked() || input.Shortcut(0, ui.KeyEscape) {
						a.taglineEditing = false
					}
				})
			} else {
				label := a.settings.Tagline
				if label == "" {
					label = a.T("添加书架文案")
				}
				tag := ui.ButtonBase(c).Label(a.T("双击编辑书架文案")).Justify(ui.Start).AlignItems(ui.Start).TextColor(tk.TextDescription).FontSize(12).Children(func() { ui.Text(c, label).MaxLines(2) })
				if tag.DoubleClicked() || tag.Shortcut(0, ui.KeyF2) {
					a.taglineDraft = a.settings.Tagline
					a.taglineEditing = true
				}
			}
		})
		if a.button(c, "导入书籍", action.Primary).Clicked() {
			a.importReady = nil
			a.importErrors = nil
			a.importDone = 0
			a.importAdded = 0
			a.importSkipped = 0
			a.importCurrent = ""
			a.openModal("import")
		}
	})
	ui.Row(c).Grow(1).Basis(0).MinHeight(0).Gap(25).AlignItems(ui.Stretch).Children(func() {
		ui.Column(c).Grow(1).Basis(0).MinWidth(0).Gap(12).Children(func() {
			field.Input(c, &a.filter, field.InputProps{Variant: field.InputFilled, Prefix: lucide.Search(), Placeholder: a.T("搜索书名或作者")}).Label(a.T("搜索书名或作者"))
			ui.Row(c).Justify(ui.SpaceBetween).Children(func() { a.muted(c, a.T("全部书籍")); a.muted(c, a.T("最近阅读")) })
			ui.Scroll(c).Grow(1).Basis(0).MinHeight(0).Children(func() {
				ui.Column(c).Gap(3).Children(func() {
					n := 0
					query := strings.ToLower(a.filter)
					for _, book := range a.books {
						if !strings.Contains(strings.ToLower(book.Title+" "+book.Author), query) {
							continue
						}
						n++
						a.bookRow(c.Key(book.ID), book)
					}
					if n == 0 {
						ui.Column(c).Padding(35, 10).Gap(10).Center().Children(func() {
							ui.Icon(c, lucide.BookOpen()).FontSize(32).TextColor(tk.TextQuaternary)
							a.muted(c, a.T("没有找到这本书"))
							if len(a.books) == 0 {
								if a.button(c, "导入书籍", action.Default).Clicked() {
									a.openModal("import")
								}
							}
						})
					}
				})
			})
			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				ui.Icon(c, lucide.Upload()).FontSize(13).TextColor(tk.TextDescription)
				a.muted(c, a.T("支持拖入多本 TXT / EPUB"))
			})
		})
		ui.Column(c).Width(232).Shrink(0).Padding(0, 0, 0, 24).Border(1, tk.BorderSecondary).BorderWidth(0, 0, 0, 1).Gap(14).Children(func() { a.details(c) })
	})
}

// drawCover 按书籍 ID 缓存解码后的封面；读取失败时退回文本封面。
func (a *App) drawCover(c *ui.Context, book library.Book, width, height float32) {
	if book.Cover {
		src, exists := a.coverImages[book.ID]
		if !exists {
			data, err := os.ReadFile(a.store.CoverPath(book.ID))
			if err == nil {
				src, _ = ui.DecodeImage(data)
			}
			a.coverImages[book.ID] = src
		}
		if src != nil {
			ui.Image(c, src).Size(width, height).Radius(4).Fit(ui.Cover)
			return
		}
	}
	colors := []string{"#eeeae0", "#e4ebe5", "#ebe5ef"}
	ink := []string{"#686457", "#53685c", "#75657d"}
	n := 0
	if len(book.ID) > 0 {
		n = int(book.ID[0]) % 3
	}
	runes := []rune(book.Title)
	title := string(runes[:min(4, len(runes))])
	if len(runes) > 2 {
		title = string(runes[:2]) + "\n" + string(runes[2:min(4, len(runes))])
	}
	ui.Column(c).Size(width, height).Radius(3).Background(ui.Hex(colors[n])).Center().Padding(3).Children(func() { ui.Text(c, title).FontSize(12).TextColor(ui.Hex(ink[n])).TextAlign(ui.Center) })
}

// bookRow 区分单击选择与双击阅读，并将右键命令绑定到对应书籍 ID。
func (a *App) bookRow(c *ui.Context, book library.Book) {
	tk := theme.TokensOf(c)
	row := ui.ButtonBase(c).FillWidth().Padding(9, 10).Radius(9).Row().Gap(12).AlignItems(ui.Center).Label(book.Title)
	if book.ID == a.selected {
		row.Background(tk.FillTertiary).Border(1, tk.BorderSecondary)
	} else if row.Hovered() {
		row.Background(tk.FillQuaternary)
	}
	row.Children(func() {
		a.drawCover(c, book, 38, 52)
		ui.Column(c).Grow(1).Basis(0).MinWidth(0).Gap(6).Children(func() {
			ui.Text(c, book.Title).FontWeight(500).SingleLine().Ellipsis("…")
			author := book.Author
			if author == "" {
				author = a.T("未知作者")
			}
			a.muted(c, author+" · "+book.Format)
		})
		ui.Column(c).Width(45).Gap(7).Children(func() {
			label := fmt.Sprintf("%.1f%%", book.Progress())
			if book.Progress() == 0 {
				label = a.T("未读")
			}
			if book.Finished {
				label = a.T("已读完")
			}
			ui.Text(c, label).FontSize(11).TextColor(tk.TextDescription).AlignSelf(ui.End)
			progress(c, float32(book.Progress()/100), 45)
		})
	})
	if row.Clicked() {
		a.selected = book.ID
	}
	if row.DoubleClicked() {
		a.startReading(book.ID, -1)
	}
	label := "开始阅读"
	if book.Position > 0 {
		label = "继续阅读"
	}
	key := overlay.ContextMenu(c, row, overlay.DropdownMenuProps{Items: []overlay.MenuItem{{Key: "read", Label: a.T(label), Icon: lucide.Play()}, {Key: "locate", Label: a.T("定位阅读位置"), Icon: lucide.MapPin()}, {Key: "edit", Label: a.T("编辑书籍信息"), Icon: lucide.FilePenLine()}, {Key: "reveal", Label: a.T("打开书籍所在位置"), Icon: lucide.FolderOpen()}, {Divider: true}, {Key: "remove", Label: a.T("移出书架"), Icon: lucide.ArchiveX(), Danger: true}}})
	if key != "" {
		a.handleBookAction(book.ID, key)
	}
}
func progress(c *ui.Context, value, width float32) {
	tk := theme.TokensOf(c)
	ui.Box(c).Width(width).Height(3).Radius(2).Background(tk.FillSecondary).Children(func() {
		ui.Box(c).WidthPercent(max(0, min(100, value*100))).Height(3).Radius(2).Background(ui.Hex("#7d9587"))
	})
}

// details 显示选中书籍的进度与正文摘要，摘要按阅读位置缓存。
func (a *App) details(c *ui.Context) {
	book := a.selectedBook()
	if book == nil {
		a.muted(c, a.T("请选择一本书"))
		return
	}
	a.muted(c, a.T("接着上次读"))
	ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
		a.drawCover(c, *book, 46, 64)
		ui.Column(c).Grow(1).MinWidth(0).Gap(5).Children(func() {
			ui.Text(c, book.Title).FontSize(17).FontWeight(600).MaxLines(2)
			author := book.Author
			if author == "" {
				author = a.T("未知作者")
			}
			a.muted(c, author)
		})
	})
	ui.Row(c).Justify(ui.SpaceBetween).Children(func() { a.muted(c, a.T("阅读进度")); a.muted(c, fmt.Sprintf("%.1f%%", book.Progress())) })
	progress(c, float32(book.Progress()/100), 207)
	text, cached := a.excerpts[book.ID]
	if !cached {
		if f, err := os.Open(a.store.TextPath(book.ID)); err == nil {
			_, _ = f.Seek(int64(book.Position), 0)
			buf := make([]byte, 360)
			n, _ := f.Read(buf)
			f.Close()
			for n > 0 && !utf8.Valid(buf[:n]) {
				n--
			}
			text = strings.ReplaceAll(string(buf[:n]), "\n", " ")
		}
		a.excerpts[book.ID] = text
	}
	ui.Text(c, text).FontSize(13).TextColor(theme.TokensOf(c).TextDescription).LineHeight(1.9).MaxLines(4).MinHeight(94)
	label := "开始阅读"
	if book.Position > 0 {
		label = "继续阅读"
	}
	if a.button(c, label, action.Primary).FillWidth().Height(36).Clicked() {
		a.startReading(book.ID, -1)
	}
	a.divider(c)
	if a.button(c, "定位阅读位置", action.Default).FillWidth().Clicked() {
		a.openSearch(book.ID)
	}
	ui.Column(c).Gap(5).Children(func() {
		a.muted(c, a.T("双击书籍直接阅读。"))
		a.muted(c, a.T("右键书籍，查看更多操作。"))
	})
}

// 阅读条必须复制主题后清空背景；修改共享主题会让书架也变透明。
// 只把原生窗口设为透明仍不够，MyGo 绘制内容时也需要透明的主题背景。
var transparentLightTheme = func() *ui.Theme {
	copy := *theme.Default().Theme(false)
	copy.Background = ui.Transparent
	return &copy
}()
var transparentDarkTheme = func() *ui.Theme { copy := *theme.Default().Theme(true); copy.Background = ui.Transparent; return &copy }()

// ReaderView 构建透明阅读条；文字区域统一处理拖动和双击，工具栏独立接收点击。
func (a *App) ReaderView(c *ui.Context) {
	readerTheme := transparentLightTheme
	if a.settings.Theme == "dark" {
		readerTheme = transparentDarkTheme
	}
	c.SetTheme(readerTheme)
	tk := theme.TokensOf(c)
	if a.engine == nil {
		return
	}
	page := a.engine.Pages[a.pageIndex]
	root := ui.Column(c).Fill().Gap(4)
	root.HandleInput(a.readerScrollInput)
	root.Children(func() {
		text := ui.Box(c).FillWidth().Padding(4, 8).Radius(4).Background(ui.RGBA(24, 24, 24, float32(a.settings.BackgroundOpacity)))
		text.HandleInput(a.readerTextInput)
		text.Children(func() {
			ui.Text(c, page.Text).Font(a.settings.FontFamily).FontSize(float32(a.settings.FontSize)).LineHeight(1.7).TextColor(ui.Hex(a.settings.TextColor).Alpha(float32(a.settings.TextOpacity)))
		})
		if root.Hovered() {
			ui.Row(c).AlignSelf(ui.Center).Background(tk.BgElevated).Border(1, tk.BorderSecondary).Radius(8).Padding(2).Children(func() {
				if a.iconButton(c, lucide.ChevronLeft(), "上一段", false).Size(27, 25).Clicked() {
					a.turn(-1)
				}
				icon := lucide.Play()
				if a.settings.AutoRead {
					icon = lucide.Pause()
				}
				if a.iconButton(c, icon, "自动阅读", a.settings.AutoRead).Size(27, 25).Clicked() {
					a.toggleAuto()
				}
				if a.iconButton(c, lucide.ChevronRight(), "下一段", false).Size(27, 25).Clicked() {
					a.turn(1)
				}
				if a.iconButton(c, lucide.SlidersHorizontal(), "阅读设置", false).Size(27, 25).Clicked() {
					a.page = "settings"
					a.showMain()
				}
				if a.iconButton(c, lucide.EyeOff(), "一键隐藏", false).Size(27, 25).Clicked() {
					a.hideAll()
				}
			})
		}
	})
	key := overlay.ContextMenu(c, root, overlay.DropdownMenuProps{Items: []overlay.MenuItem{{Key: "auto", Label: a.T("自动阅读"), Icon: lucide.Play()}, {Key: "library", Label: a.T("打开书架"), Icon: lucide.Library()}, {Key: "settings", Label: a.T("阅读设置"), Icon: lucide.SlidersHorizontal()}, {Key: "locate", Label: a.T("定位阅读位置"), Icon: lucide.MapPin()}, {Key: "hide", Label: a.T("一键隐藏"), Icon: lucide.EyeOff()}}})
	switch key {
	case "auto":
		a.toggleAuto()
	case "library":
		a.page = "library"
		a.showMain()
	case "settings":
		a.page = "settings"
		a.showMain()
	case "locate":
		a.openSearch(a.active)
	case "hide":
		a.hideAll()
	}
}

// readerScroll 对滚轮事件限频，避免一次滚动连续越过多段正文。
func (a *App) readerScroll(dy float32) {
	if time.Since(a.lastWheel) <= 120*time.Millisecond {
		return
	}
	a.lastWheel = time.Now()
	if dy > 0 {
		a.turn(1)
	} else {
		a.turn(-1)
	}
}

var _ = mygo.App
