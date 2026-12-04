// Copyright (c) 2026 HalKlein.
// SPDX-License-Identifier: MIT
//
// 作者：HalKlein
// 文件职责：Unicode 边界、搜索偏移和阅读计时检查。

package reader

import (
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

// TestGraphemePaginationAndStablePosition 验证 emoji 和组合字符不被拆开，重排后仍可定位原位置。
func TestGraphemePaginationAndStablePosition(t *testing.T) {
	text := strings.Repeat("👨‍👩‍👧‍👦e\u0301🇨🇳你好", 8)
	e := New(text, 10, 1)
	for _, page := range e.Pages {
		if !utf8.ValidString(page.Text) || strings.HasPrefix(page.Text, "\u0301") {
			t.Fatal("split grapheme")
		}
		if e.Text[page.Start:page.End] != page.Text {
			t.Fatal("offset mismatch")
		}
	}
	offset := e.Pages[2].Start
	changed := New(text, 30, 2)
	page := changed.Pages[changed.FindPage(offset)]
	if offset < page.Start || offset >= page.End {
		t.Fatal("lost character position")
	}
	if e.FindPage(len(text)) != len(e.Pages)-1 {
		t.Fatal("end offset")
	}
}

// TestUnicodeSearchOffsetsAndLimit 验证大小写转换改变字节长度后的原文偏移、摘要及结果上限。
func TestUnicodeSearchOffsetsAndLimit(t *testing.T) {
	text := "İ 中文🙂 İ 中文🙂"
	e := New(text, 10, 1)
	hits := e.Search("中文🙂", 200)
	if len(hits) != 2 {
		t.Fatal(hits)
	}
	for _, hit := range hits {
		if !strings.HasPrefix(text[hit.Offset:], "中文🙂") || !utf8.ValidString(hit.Snippet) {
			t.Fatal(hit)
		}
	}
	if len(e.Search("中", 1)) != 1 {
		t.Fatal("limit")
	}
	if len(e.Search(" ", 200)) != 0 {
		t.Fatal("blank query")
	}
	for _, query := range []string{"i", "i 中文", "🙂 i"} {
		hits := e.Search(query, 200)
		if len(hits) == 0 {
			t.Fatalf("missing folded match: %q", query)
		}
		for _, hit := range hits {
			if !utf8.ValidString(text[hit.Offset:]) || !utf8.ValidString(hit.Snippet) {
				t.Fatal(hit)
			}
		}
	}
}

// TestAutoReadingTiming 检查按可见字素计时和最短停留时长。
func TestAutoReadingTiming(t *testing.T) {
	e := New("一二三四五\n1234567890", 10, 1)
	if e.Pages[0].Delay(5) != time.Second {
		t.Fatal(e.Pages[0])
	}
	if (Page{Characters: 1}).Delay(30) < 350*time.Millisecond {
		t.Fatal("minimum delay")
	}
}
