// Copyright (c) 2026 HalKlein.
// SPDX-License-Identifier: MIT
//
// 作者：HalKlein
// 文件职责：字素分页、阅读位置映射和正文搜索。

// Package reader 提供与界面无关的分页、定位搜索和自动阅读计时。
package reader

import (
	"sort"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/rivo/uniseg"
)

// Page 表示阅读条的一段内容；Start 包含起点，End 不包含终点，均为 UTF-8 字节偏移。
type Page struct {
	Start, End int
	Text       string
	Characters int // 非空白扩展字素数量，用于自动阅读停留时间。
}

// Hit 保存正文匹配的原始字节位置、上下文摘要及按字节计算的百分比。
type Hit struct {
	Offset   int
	Snippet  string
	Progress float64
}

// Engine 持有规范化正文和当前排版生成的各段，不负责磁盘或 UI 状态。
type Engine struct {
	Text  string
	Pages []Page
}

// New 按每行字数和显示行数排版正文；字数单位为扩展字素，避免拆开 emoji 或组合字符。
// 页面边界使用 UTF-8 字节偏移，与托管正文和持久化的阅读位置保持一致。
func New(text string, width, lines int) *Engine {
	e := &Engine{Text: text}
	width = max(10, min(80, width))
	lines = max(1, min(5, lines))
	g := uniseg.NewGraphemes(text)
	var rows []Page
	var row strings.Builder
	start, end, count, visible := 0, 0, 0, 0
	flush := func() {
		if row.Len() > 0 {
			rows = append(rows, Page{start, end, row.String(), visible})
			row.Reset()
			count = 0
			visible = 0
		}
	}
	for g.Next() {
		from, to := g.Positions()
		s := g.Str()
		if count == 0 {
			start = from
		}
		end = to
		if s == "\n" || s == "\r" || s == "\r\n" {
			flush()
			continue
		}
		row.WriteString(s)
		count++
		if strings.TrimSpace(s) != "" {
			visible++
		}
		if count >= width {
			flush()
		}
	}
	flush()
	for i := 0; i < len(rows); i += lines {
		group := rows[i:min(i+lines, len(rows))]
		parts := make([]string, len(group))
		n := 0
		for j, row := range group {
			parts[j] = row.Text
			n += row.Characters
		}
		e.Pages = append(e.Pages, Page{group[0].Start, group[len(group)-1].End, strings.Join(parts, "\n"), n})
	}
	if len(e.Pages) == 0 {
		e.Pages = []Page{{0, 0, "", 0}}
	}
	return e
}

// FindPage 二分查找包含 offset 的段落；到达或超过末尾时返回最后一段。
func (e *Engine) FindPage(offset int) int {
	i := sort.Search(len(e.Pages), func(i int) bool { return e.Pages[i].End > offset })
	return min(i, len(e.Pages)-1)
}

// Delay 按非空白字素数和每秒阅读速度计算停留时长，最短为 350 毫秒。
func (p Page) Delay(speed int) time.Duration {
	speed = max(1, min(30, speed))
	return max(350*time.Millisecond, time.Duration(max(1, p.Characters))*time.Second/time.Duration(speed))
}

// Search 执行忽略 Unicode 大小写的子串搜索，最多返回 200 个不重叠匹配。
// 结果位置始终指向原始正文，摘要只在 Unicode 码点边界截取。
func (e *Engine) Search(query string, limit int) []Hit {
	query = strings.TrimSpace(query)
	if query == "" || limit < 1 {
		return nil
	}
	limit = min(limit, 200)
	// 转小写可能改变 UTF-8 长度；只记录偏移差发生变化的位置，避免每字节分配一个整数。
	var folded strings.Builder
	type shift struct{ at, delta int }
	shifts := []shift{{0, 0}}
	for offset, r := range e.Text {
		s := string(unicode.ToLower(r))
		folded.WriteString(s)
		delta := offset + utf8.RuneLen(r) - folded.Len()
		if delta != shifts[len(shifts)-1].delta {
			shifts = append(shifts, shift{folded.Len(), delta})
		}
	}
	originalOffset := func(at int) int {
		i := sort.Search(len(shifts), func(i int) bool { return shifts[i].at > at }) - 1
		return at + shifts[max(0, i)].delta
	}
	haystack := folded.String()
	needle := strings.Map(unicode.ToLower, query)
	var hits []Hit
	for from := 0; from < len(haystack) && len(hits) < limit; {
		index := strings.Index(haystack[from:], needle)
		if index < 0 {
			break
		}
		index += from
		offset := originalOffset(index)
		to := originalOffset(index + len(needle))
		left := offset
		for n := 0; n < 22 && left > 0; n++ {
			_, size := utf8.DecodeLastRuneInString(e.Text[:left])
			left -= size
		}
		right := to
		for n := 0; n < 38 && right < len(e.Text); n++ {
			_, size := utf8.DecodeRuneInString(e.Text[right:])
			right += size
		}
		snippet := strings.ReplaceAll(e.Text[left:right], "\n", " ")
		if left > 0 {
			snippet = "…" + snippet
		}
		if right < len(e.Text) {
			snippet += "…"
		}
		hits = append(hits, Hit{offset, snippet, float64(offset) * 100 / float64(max(1, len(e.Text)))})
		from = index + len(needle)
	}
	return hits
}
