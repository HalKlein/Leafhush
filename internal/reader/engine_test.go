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

// TestEnglishWordWrapAndVisualWidth 验证纯中文保持 20 字容量、纯英文按词边界折行且大写行宽度受控。
func TestEnglishWordWrapAndVisualWidth(t *testing.T) {
	cjk := strings.Repeat("字", 40)
	cjkEngine := New(cjk, 20, 1)
	if len(cjkEngine.Pages) != 2 || len([]rune(cjkEngine.Pages[0].Text)) != 20 || len([]rune(cjkEngine.Pages[1].Text)) != 20 {
		t.Fatalf("unexpected CJK wrap: %+v", cjkEngine.Pages)
	}

	prose := "The quick brown fox jumps over the lazy dog while reading quietly on a desktop corner."
	e := New(prose, 20, 1)
	if len(e.Pages) < 2 {
		t.Fatalf("expected English prose to wrap across multiple rows: %+v", e.Pages)
	}
	if len(e.Pages[0].Text) < 30 || len(e.Pages[0].Text) > 40 {
		t.Fatalf("expected first English row to fit ~30-40 chars, got %d (%q)", len(e.Pages[0].Text), e.Pages[0].Text)
	}
	words := strings.Fields(prose)
	var rebuilt []string
	for _, page := range e.Pages {
		if strings.HasPrefix(page.Text, " ") || strings.HasSuffix(page.Text, " ") {
			t.Fatalf("unexpected leading/trailing whitespace: %q", page.Text)
		}
		rebuilt = append(rebuilt, strings.Fields(page.Text)...)
	}
	if strings.Join(rebuilt, " ") != strings.Join(words, " ") {
		t.Fatalf("word boundary split detected: got %q want %q", strings.Join(rebuilt, " "), strings.Join(words, " "))
	}
	for offset := 0; offset < len(prose); offset++ {
		page := e.Pages[e.FindPage(offset)]
		if offset < page.Start || offset >= page.End {
			t.Fatalf("offset %d out of range [%d, %d)", offset, page.Start, page.End)
		}
	}

	caps := strings.Repeat("ABCDEFGH ", 6)
	capsEngine := New(strings.TrimSpace(caps), 20, 1)
	for _, page := range capsEngine.Pages {
		if len([]rune(page.Text)) > 34 {
			t.Fatalf("all-caps line exceeded visual width bound: %q (%d)", page.Text, len([]rune(page.Text)))
		}
	}
}

// TestMixedChineseEnglishWrapping 验证中英混排保留英文整词并维持重排后的字节偏移连续性。
func TestMixedChineseEnglishWrapping(t *testing.T) {
	text := "在 Go 中使用 goroutine 处理并发任务 and keep reading smoothly across lines without slicing words."
	e := New(text, 20, 1)
	joined := make([]string, len(e.Pages))
	for i, page := range e.Pages {
		joined[i] = page.Text
	}
	combined := strings.Join(joined, "\n")
	for _, token := range []string{"goroutine", "reading", "smoothly", "without", "slicing"} {
		if !strings.Contains(combined, token) {
			t.Fatalf("token %q was split across rows:\n%s", token, combined)
		}
	}
	reflowed := New(text, 32, 2)
	for offset := 0; offset < len(text); offset++ {
		page := reflowed.Pages[reflowed.FindPage(offset)]
		if offset < page.Start || offset >= page.End {
			t.Fatalf("reflow offset %d out of range [%d, %d)", offset, page.Start, page.End)
		}
	}
}

// TestOversizedTokenFallback 验证超长不可断词按字素边界切分且覆盖全部字节偏移。
func TestOversizedTokenFallback(t *testing.T) {
	token := strings.Repeat("abcdefghij", 6)
	e := New(token, 10, 1)
	if len(e.Pages) < 3 {
		t.Fatalf("expected oversized token to split into multiple rows: %+v", e.Pages)
	}
	for _, page := range e.Pages {
		if !utf8.ValidString(page.Text) || e.Text[page.Start:page.End] != page.Text {
			t.Fatalf("invalid page slice: %+v", page)
		}
	}
	for offset := 0; offset < len(token); offset++ {
		page := e.Pages[e.FindPage(offset)]
		if offset < page.Start || offset >= page.End {
			t.Fatalf("offset %d out of range [%d, %d)", offset, page.Start, page.End)
		}
	}
}

// TestGraphemeNotSplitOnSpaceCombiningMark 验证 " \u0301"、"\u200b\u0301" 与 "\u200b\u093e" 在段首、段中和精确行满边界均不会被拆裂。
func TestGraphemeNotSplitOnSpaceCombiningMark(t *testing.T) {
	for _, text := range []string{
		strings.Repeat("a", 19) + " \u0301hello",
		strings.Repeat("a", 19) + "\u200b\u0301hello",
		strings.Repeat("a", 20) + "\u200b\u0301hello",
		strings.Repeat("a", 20) + "\u200b\u093ehello",
		strings.Repeat("i", 20) + "\u200b\u0301hello",
		strings.Repeat("i", 20) + "\u200b\u093ehello",
		"\u200b\u0301hello",
		"\u200b\u093ehello",
		"   \u200b\u0301hello",
		"   \u200b\u093ehello",
		"(" + strings.Repeat(" ", 25) + "\u200b\u0301hello)",
		"(" + strings.Repeat(" ", 25) + "\u200b\u093ehello)",
	} {
		e := New(text, 10, 1)
		for _, page := range e.Pages {
			if !utf8.ValidString(page.Text) || strings.HasPrefix(page.Text, "\u0301") || strings.HasPrefix(page.Text, "\u093e") {
				t.Fatalf("split grapheme cluster in %q: %q (%+v)", text, page.Text, page)
			}
		}
		for offset := 0; offset < len(text); offset++ {
			page := e.Pages[e.FindPage(offset)]
			if offset < page.Start || offset >= page.End {
				t.Fatalf("offset %d out of range [%d, %d) in %q", offset, page.Start, page.End, text)
			}
		}
	}
}

// TestOversizedTrailingSpaceAndByteContinuity 验证超长词尾随空白、LB13/LB14 内部空白与零宽相邻空白不产生前导/尾随空格或空洞。
func TestOversizedTrailingSpaceAndByteContinuity(t *testing.T) {
	cases := []string{
		strings.Repeat("a", 40) + " word",
		strings.Repeat("a", 40) + " 12345678901234567890",
		strings.Repeat(" ", 45) + "Hello",
		strings.Repeat("a", 20) + " !",
		"(" + strings.Repeat(" ", 30) + "hello)",
		"   \u200bHello",
		"hello   \u200b",
		strings.Repeat("字", 20) + strings.Repeat(" ", 30) + "\u200e",
	}
	for _, text := range cases {
		width := 10
		if strings.HasPrefix(text, "字") {
			width = 20
		}
		e := New(text, width, 1)
		for _, page := range e.Pages {
			if strings.HasPrefix(page.Text, " ") || strings.HasSuffix(page.Text, " ") || strings.HasSuffix(page.Text, "\u200b") || strings.HasSuffix(page.Text, "\u200e") {
				t.Fatalf("unexpected leading/trailing space or format char in %q (input %q)", page.Text, text)
			}
		}
		for offset := 0; offset < len(text); offset++ {
			page := e.Pages[e.FindPage(offset)]
			if offset < page.Start || offset >= page.End {
				t.Fatalf("byte gap at offset %d in input %q: page=%+v all=%+v", offset, text, page, e.Pages)
			}
		}
	}
	// 纯空白加任意零宽格式字符均不应生成非空假页。
	for _, s := range []string{"   \u200b   ", "   \u200c   ", "   \u200d   "} {
		emptyZW := New(s, 10, 1)
		if len(emptyZW.Pages) != 1 || emptyZW.Pages[0].Text != "" || emptyZW.Pages[0].Characters != 0 {
			t.Fatalf("expected empty fallback page for %q, got %+v", s, emptyZW.Pages)
		}
	}
}

// TestZeroWidthCharsDoNotConsumeWidthOrDelay 验证零宽字符与软连字符不占行宽也不虚增停留时长。
func TestZeroWidthCharsDoNotConsumeWidthOrDelay(t *testing.T) {
	for _, zw := range []string{"\u200b", "\u00ad"} {
		text := strings.Repeat("字"+zw, 20)
		e := New(text, 20, 1)
		if len(e.Pages) != 1 {
			t.Fatalf("zero-width char %q forced wrap: %+v", zw, e.Pages)
		}
		if e.Pages[0].Characters != 20 {
			t.Fatalf("zero-width char %q counted toward Characters: got %d want 20", zw, e.Pages[0].Characters)
		}
		if e.Pages[0].Delay(5) != 4*time.Second {
			t.Fatalf("zero-width char %q inflated Delay: got %v want 4s", zw, e.Pages[0].Delay(5))
		}
	}
}

// TestUnicodeMandatoryLineBreaksAndFindPageBoundaries 验证强制换行符切分及 FindPage 边界安全性。
func TestUnicodeMandatoryLineBreaksAndFindPageBoundaries(t *testing.T) {
	text := "第一行\u2028第二行\f第三行\r\n\r\n   \n第四行"
	e := New(text, 20, 1)
	if len(e.Pages) != 4 {
		t.Fatalf("expected 4 pages, got %d: %+v", len(e.Pages), e.Pages)
	}
	for _, page := range e.Pages {
		if strings.ContainsAny(page.Text, "\r\n\f\v\u0085\u2028\u2029") {
			t.Fatalf("mandatory break leaked into page text: %q", page.Text)
		}
	}
	for _, offset := range []int{-5, 0, strings.Index(text, "\r\n") + 1, strings.Index(text, "   "), len(text) + 5} {
		idx := e.FindPage(offset)
		if idx < 0 || idx >= len(e.Pages) {
			t.Fatalf("FindPage(%d) returned out-of-range index %d", offset, idx)
		}
	}
	if idx := (&Engine{}).FindPage(0); idx != 0 {
		t.Fatalf("empty Engine.FindPage(0) = %d, want 0", idx)
	}
}

// TestEastAsianAmbiguousPunctAndWideLatinUnits 验证歧义全角标点与宽拉丁字符按保守宽度换行。
func TestEastAsianAmbiguousPunctAndWideLatinUnits(t *testing.T) {
	dialogue := "“你怎么了？”她问，“没什么……”他说——“只是有点累……”——然后转身走了。"
	e := New(dialogue, 20, 1)
	for _, page := range e.Pages {
		if len([]rune(page.Text)) > 20 {
			t.Fatalf("CJK dialogue row exceeded 20 glyphs: %q (%d)", page.Text, len([]rune(page.Text)))
		}
	}
	url := "https://www.wikimedia.org/community/programming/minimum/maximum/summary"
	urlEngine := New(url, 20, 1)
	if len(urlEngine.Pages) < 2 {
		t.Fatalf("expected wide URL to wrap across rows: %+v", urlEngine.Pages)
	}
}

// TestSubregionalFlagCJKExtAndSoftHyphen 验证子区域旗帜行尾不丢标签、CJK 扩展区保持 1 em 容量及软连字符断行显示 "-"。
func TestSubregionalFlagCJKExtAndSoftHyphen(t *testing.T) {
	const flagEngland = "🏴\U000E0067\U000E0062\U000E0065\U000E006E\U000E0067\U000E007F"
	for _, s := range []string{
		"Welcome to England " + flagEngland,
		"Welcome to England " + flagEngland + "   ",
		flagEngland + " " + strings.Repeat("a", 40),
	} {
		e := New(s, 10, 1)
		found := false
		for _, page := range e.Pages {
			if strings.Contains(page.Text, "🏴") {
				found = true
				if !strings.Contains(page.Text, flagEngland) {
					t.Fatalf("subregional flag tag sequence truncated in %q: got %q", s, page.Text)
				}
			}
		}
		if !found {
			t.Fatalf("flag missing in %+v", e.Pages)
		}
	}

	// CJK 扩展 B 汉字、注音、带圈汉字均应按 1 em 全角计宽，20 字在 width=20 下恰好 1 页。
	for _, ch := range []string{"𠀀", "ㄅ", "㈠"} {
		e := New(strings.Repeat(ch, 20), 20, 1)
		if len(e.Pages) != 1 {
			t.Fatalf("expected 20 %q glyphs to fit 1 page at width=20, got %d: %+v", ch, len(e.Pages), e.Pages)
		}
	}

	// 行内制表符与全角宽空格应消耗对应宽度预算，避免长行不折行。
	if len(New("col1\tcol2\tcol3\tcol4", 10, 1).Pages) < 2 {
		t.Fatal("expected inline tabs to consume visual width and wrap")
	}
	if len(New(strings.Repeat("字\u2003", 15), 20, 1).Pages) < 2 {
		t.Fatal("expected em-space U+2003 to consume full width and wrap")
	}

	// 软连字符在跨行断开时显示 "-"，未断开时不显示 "-"。
	broken := New("xxxxxxxxxx inter\u00adnational", 10, 1)
	if len(broken.Pages) != 2 || broken.Pages[0].Text != "xxxxxxxxxx inter-" || broken.Pages[1].Text != "national" {
		t.Fatalf("unexpected soft-hyphen break output: %+v", broken.Pages)
	}
	unbroken := New("inter\u00adnational", 20, 1)
	if len(unbroken.Pages) != 1 || strings.Contains(unbroken.Pages[0].Text, "-") {
		t.Fatalf("unbroken soft-hyphen should not insert visible '-': %+v", unbroken.Pages)
	}
}
