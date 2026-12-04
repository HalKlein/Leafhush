// Copyright (c) 2026 HalKlein.
// SPDX-License-Identifier: MIT
//
// 作者：HalKlein
// 文件职责：关于、更新、导入、定位和书籍编辑对话框。

package app

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/HalKlein/Leafhush/internal/assets"
	"github.com/HalKlein/Leafhush/internal/update"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/feedback"
	"github.com/lobehub/lobe-mygo/pkg/field"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

// modals 按对话框类型使用独立组件键，关闭导入窗口时取消未完成的导入任务。
func (a *App) modals(c *ui.Context) {
	if !a.modalOpen {
		return
	}
	wasOpen := a.modalOpen
	titles := map[string]string{"about": "关于拾页", "release": "发现新版本", "import": "导入书籍", "edit": "编辑书籍信息", "locate": "定位阅读位置", "remove": "移出书架？"}
	properties := feedback.ModalProps{Title: a.T(titles[a.modal]), Width: 470, NoFooter: true}
	feedback.Modal(c.Key("modal-"+a.modal), &a.modalOpen, properties, func() {
		ui.Column(c).Gap(16).Children(func() {
			switch a.modal {
			case "about":
				a.aboutBody(c)
			case "release":
				a.releaseBody(c)
			case "import":
				a.importBody(c)
			case "locate":
				a.locateBody(c)
			case "edit":
				a.editBody(c)
			case "remove":
				a.removeBody(c)
			}
		})
	})
	if wasOpen && !a.modalOpen && a.modal == "import" && a.importing && a.importCancel != nil {
		a.importCancel()
	}
}
func (a *App) closeButton(c *ui.Context, label string) {
	ui.Row(c).Justify(ui.End).Children(func() {
		if a.button(c, label, action.Primary).Clicked() {
			a.modalOpen = false
		}
	})
}

// aboutBody 展示作者 HalKlein、项目入口、实际构建版本和更新状态。
func (a *App) aboutBody(c *ui.Context) {
	ui.Column(c).Gap(5).Children(func() {
		ui.Text(c, a.T("让阅读，轻一点。")).FontSize(13)
		a.muted(c, a.T("一款留在桌面角落的轻量阅读器。"))
	})
	ui.Row(c).Justify(ui.SpaceBetween).Children(func() { a.muted(c, a.T("作者")); ui.Text(c, "HalKlein").FontSize(12) })
	ui.Row(c).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
		a.muted(c, a.T("项目"))
		link := ui.ButtonBase(c).Label("GitHub HalKlein / Leafhush").Row().Gap(7).AlignItems(ui.Center).Children(func() {
			ui.Icon(c, githubIcon).FontSize(15)
			ui.Text(c, "HalKlein / Leafhush").FontSize(12)
			ui.Icon(c, lucide.ExternalLink()).FontSize(13)
		})
		if link.Clicked() {
			a.openProject(update.ProjectURL)
		}
	})
	a.divider(c)
	ui.Row(c).Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
		ui.Column(c).Gap(4).Children(func() { ui.Text(c, "v"+update.Version).FontWeight(500); a.muted(c, a.T("当前版本")) })
		if a.button(c, "检查更新", action.Default).Disabled(a.updateBusy).Clicked() {
			a.checkUpdates()
		}
	})
	switch {
	case a.updateBusy:
		a.muted(c, a.T("正在检查更新…"))
	case a.updateError != "":
		ui.Column(c).Gap(4).Children(func() {
			a.muted(c, a.T("无法连接，请稍后重试"))
			ui.Text(c, a.updateError).FontSize(11).TextColor(theme.TokensOf(c).TextDescription).MaxLines(2)
		})
	case a.updateResult.NoRelease:
		a.muted(c, a.T("项目尚未发布正式版本"))
	case a.updateResult.Available:
		ui.Row(c).Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
			ui.Text(c, a.T("发现新版本")+" "+a.updateResult.Release.Tag).FontSize(12)
			if a.button(c, "查看更新", action.Default).Clicked() {
				a.modal = "release"
			}
		})
	case a.updateResult.Release.Tag != "":
		a.muted(c, a.T("已是最新版本"))
	default:
		if a.settings.AutoCheckUpdates {
			a.muted(c, a.T("每次启动时自动检测"))
		}
	}
	if a.settingSwitch(c, "启动时检查新版本", "每次启动时在后台检测，可随时关闭。", &a.settings.AutoCheckUpdates) {
		a.saveSettings()
	}
	a.closeButton(c, "知道了")
}

var githubIcon = ui.MustParseSVG(assets.GitHub)

// releaseBody 展示受长度限制的发布说明，由用户点击打开发布页下载。
func (a *App) releaseBody(c *ui.Context) {
	ui.Text(c, a.updateResult.Release.Tag).FontSize(20).FontWeight(600)
	notes := []rune(a.updateResult.Release.Notes)
	if len(notes) > 6000 {
		notes = notes[:6000]
	}
	ui.Scroll(c).MaxHeight(240).Children(func() { ui.Text(c, string(notes)).FontSize(12).LineHeight(1.6) })
	a.muted(c, a.T("更新后保留书架与阅读进度。"))
	ui.Row(c).Justify(ui.End).Gap(8).Children(func() {
		if a.button(c, "稍后", action.Text).Clicked() {
			a.modal = "about"
		}
		if a.button(c, "前往下载", action.Primary).Clicked() {
			a.openProject(a.updateResult.Release.URL)
		}
	})
}

// importBody 显示扫描清单、导入进度及逐项错误，保留取消入口。
func (a *App) importBody(c *ui.Context) {
	a.muted(c, a.T("多本书籍，一次放进书架。"))
	ui.Column(c).Padding(20, 12).Gap(12).Radius(10).Background(theme.TokensOf(c).FillQuaternary).AlignItems(ui.Center).Children(func() {
		ui.Icon(c, lucide.Files()).FontSize(26).TextColor(theme.TokensOf(c).TextDescription)
		ui.Text(c, a.T("拖入多本 TXT / EPUB")).FontWeight(500)
		ui.Row(c).Gap(8).Children(func() {
			if a.button(c, "选择书籍", action.Default).Disabled(a.importing).Clicked() {
				a.chooseFiles(false)
			}
			if a.button(c, "选择文件夹", action.Default).Disabled(a.importing).Clicked() {
				a.chooseFiles(true)
			}
		})
		a.muted(c, a.T("自动查找文件夹及所有子文件夹中的书籍"))
	})
	if len(a.importReady) > 0 && !a.importing {
		a.muted(c, fmt.Sprintf("%s %d", a.T("可导入"), len(a.importReady)))
	}
	if a.importCurrent != "" {
		a.muted(c, a.importCurrent)
	}
	if a.importDone > 0 {
		a.muted(c, fmt.Sprintf("%s %d · %s %d · %s %d", a.T("已完成"), a.importDone, a.T("已导入"), a.importAdded, a.T("已跳过"), a.importSkipped))
	}
	if len(a.importReady) > 0 {
		ui.Scroll(c).MaxHeight(130).Children(func() {
			ui.Column(c).Gap(7).Children(func() {
				limit := min(len(a.importReady), 20)
				for _, path := range a.importReady[:limit] {
					ui.Text(c.Key(path), filepath.Base(path)).FontSize(12).SingleLine().Ellipsis("…")
				}
				if len(a.importReady) > limit {
					a.muted(c, fmt.Sprintf("+ %d", len(a.importReady)-limit))
				}
			})
		})
	}
	if len(a.importErrors) > 0 {
		ui.Scroll(c).MaxHeight(100).Children(func() {
			for _, message := range a.importErrors {
				ui.Text(c, message).FontSize(11).TextColor(theme.TokensOf(c).Error)
			}
		})
	}
	a.muted(c, a.T("保留原文件，重复书籍自动跳过。"))
	ui.Row(c).Gap(8).Justify(ui.End).Children(func() {
		if a.button(c, "取消", action.Text).Clicked() {
			if a.importCancel != nil {
				a.importCancel()
			}
			a.modalOpen = false
		}
		if a.importCurrent == a.T("导入完成") && !a.importing {
			if a.button(c, "完成", action.Primary).Clicked() {
				a.modalOpen = false
			}
		} else {
			if a.button(c, "导入", action.Primary).Disabled(a.importing || len(a.importReady) == 0).Clicked() {
				a.importBooks()
			}
		}
	})
}

// locateBody 通过正文搜索返回可阅读的位置，选中结果后从对应字节偏移开始阅读。
func (a *App) locateBody(c *ui.Context) {
	book := a.selectedBook()
	if book == nil {
		return
	}
	a.muted(c, book.Title+" · "+book.Author)
	ui.Row(c).Gap(8).Children(func() {
		input := field.Input(c, &a.query, field.InputProps{Prefix: lucide.Search(), Placeholder: a.T("输入记得的文字")}).Label(a.T("定位阅读位置"))
		if a.button(c, "搜索", action.Primary).Clicked() || input.Submitted() {
			a.search()
		}
	})
	ui.Scroll(c).MaxHeight(260).MinHeight(120).Children(func() {
		ui.Column(c).Gap(8).Children(func() {
			if len(a.searchHits) == 0 {
				if a.searchPerformed {
					a.muted(c, a.T("没有找到匹配的文字"))
				} else {
					a.muted(c, a.T("搜索正文，找回想接着读的位置。"))
				}
			}
			for _, hit := range a.searchHits {
				b := ui.ButtonBase(c.Key(hit.Offset)).FillWidth().Padding(11).Radius(8).Background(theme.TokensOf(c).FillQuaternary).Children(func() {
					ui.Text(c, hit.Snippet).FontSize(12).MaxLines(3)
					a.muted(c, fmt.Sprintf("%.1f%% · %s", hit.Progress, a.T("从此处阅读")))
				})
				if b.Clicked() {
					a.startReading(book.ID, hit.Offset)
				}
			}
		})
	})
	a.closeButton(c, "取消")
}

// editBody 编辑书籍元数据和封面草稿，只有点击保存才写入书架。
func (a *App) editBody(c *ui.Context) {
	book := a.selectedBook()
	if book == nil {
		return
	}
	ui.Row(c).Gap(16).AlignItems(ui.Center).Children(func() {
		if a.editPreview != nil && !a.editClearCover {
			ui.Image(c, a.editPreview).Size(62, 82).Fit(ui.Cover).Radius(5)
		} else {
			previewBook := *book
			if a.editClearCover {
				previewBook.Cover = false
			}
			a.drawCover(c, previewBook, 62, 82)
		}
		ui.Column(c).Gap(7).Children(func() {
			if a.button(c, "更换封面", action.Default).Clicked() {
				a.chooseCover()
			}
			if a.button(c, "恢复默认封面", action.Text).Clicked() {
				a.editClearCover = true
				a.editCover = ""
				a.editPreview = nil
			}
			if a.editCover != "" {
				a.muted(c, filepath.Base(a.editCover))
			}
			if a.editClearCover {
				a.muted(c, a.T("将使用默认封面"))
			}
		})
	})
	ui.Text(c, a.T("名称")).FontSize(12)
	field.Input(c, &a.editTitle, field.InputProps{Invalid: strings.TrimSpace(a.editTitle) == ""}).Label(a.T("名称"))
	ui.Text(c, a.T("作者")).FontSize(12)
	field.Input(c, &a.editAuthor, field.InputProps{}).Label(a.T("作者"))
	ui.Row(c).Gap(8).Justify(ui.End).Children(func() {
		if a.button(c, "取消", action.Text).Clicked() {
			a.modalOpen = false
		}
		if a.button(c, "保存", action.Primary).Clicked() {
			a.saveBook()
		}
	})
}

// removeBody 确认后删除托管副本；若书籍正在阅读，先结束该阅读会话。
func (a *App) removeBody(c *ui.Context) {
	book := a.selectedBook()
	if book == nil {
		return
	}
	ui.Text(c, book.Title).FontWeight(500)
	a.muted(c, a.T("只移除书架副本和进度，原始文件会保留。"))
	ui.Row(c).Gap(8).Justify(ui.End).Children(func() {
		if a.button(c, "取消", action.Text).Clicked() {
			a.modalOpen = false
		}
		if a.button(c, "确认移出", action.Primary).Clicked() {
			if a.active == book.ID {
				a.hideAll()
				a.active = ""
				a.engine = nil
				a.showMain()
			}
			if err := a.store.Remove(book.ID); err != nil {
				a.fail(err)
				return
			}
			a.modalOpen = false
			delete(a.coverImages, book.ID)
			a.refresh()
		}
	})
}
