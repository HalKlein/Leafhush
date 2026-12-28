// Copyright (c) 2026 HalKlein.
// SPDX-License-Identifier: MIT
//
// 作者：HalKlein
// 文件职责：导入 TXT 时识别硬换行续行，将同一自然段的多行拼回单行。

package library

import (
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/width"
)

const (
	reflowWindow     = 10   // 估算局部硬换行宽度与缩进习惯时向前、向后各参考的行数。
	wrapOutlierShare = 8    // 跳过窗口内少数偏长行的比例分母，避免异常行抬高基准。
	fullLineRatio    = 0.85 // 行宽达到局部硬换行宽度该比例即视为“写满”。
	maxJoinRatio     = 1.20 // 续行宽度不超过局部硬换行宽度该比例，避免跨体裁误拼。
	minWrapColumns   = 40   // 局部行宽低于此列数（诗歌、短对话、目录）时不按“写满”拼接。
	maxWrapColumns   = 160  // 单行超过此列数视为一段一行的自然段，不参与硬换行估算与拼接。
	tabColumns       = 4    // 行首制表符在纯文本编辑器中的常见列宽。
)

// strongSentenceEnders 只列出强句末标点（含冒号：中文冒号后常另起一段写对话；不含分号、破折号与省略号）。
// trailingClosers 包含中外文闭合引号与右括号（含法/俄 » 与德语闭合 “/‘）；先剥离后再判定，避免误切句中引号与所有格。
const (
	strongSentenceEnders = "。！？.!?:：～~"
	trailingClosers      = "”’“‘」』»\"'）)]】》"
	quoteClosers         = "\"'”’“»」』"
	openingPairs         = "“‘「『«([（【《"
)

// commonAbbreviations 列出英文行尾常见不结束句子的缩写词（统一小写比较）。
var commonAbbreviations = map[string]bool{
	"mr.": true, "mrs.": true, "ms.": true, "dr.": true, "prof.": true,
	"sr.": true, "jr.": true, "st.": true, "vs.": true, "etc.": true,
	"e.g.": true, "i.e.": true, "cf.": true, "no.": true, "vol.": true,
	"ch.": true, "fig.": true,
}

type rawLine struct {
	text     string // 去除首尾空白后的显示文本。
	indented bool   // 原行是否带有行首空白缩进。
	columns  int    // 含行首缩进、仅去行尾空白的物理折行列宽。
}

// reflowParagraphs 在 Normalize 抹除空行和行首缩进前，按局部排版信号把硬换行拆开的续行拼回自然段。
// 拿不准的位置一律保留分段，不改变既有一段一行文本的行为。
func reflowParagraphs(s string) string {
	lines := parseRawLines(s)
	var paragraphs []string
	var buf strings.Builder
	inParagraph := false
	paraIndented := false

	flush := func() {
		if inParagraph {
			paragraphs = append(paragraphs, buf.String())
			buf.Reset()
			inParagraph = false
			paraIndented = false
		}
	}

	for i, line := range lines {
		if line.text == "" {
			flush()
			continue
		}
		if !inParagraph {
			buf.WriteString(line.text)
			inParagraph = true
			paraIndented = line.indented
			continue
		}
		if shouldJoin(lines, i, paraIndented) {
			buf.WriteString(joinSeparator(lines[i-1].text, line.text))
			buf.WriteString(line.text)
			continue
		}
		flush()
		buf.WriteString(line.text)
		inParagraph = true
		paraIndented = line.indented
	}
	flush()
	return strings.Join(paragraphs, "\n")
}

func parseRawLines(s string) []rawLine {
	s = strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\r", "\n")
	if strings.IndexByte(s, 0) >= 0 {
		s = strings.ReplaceAll(s, "\x00", "")
	}
	raw := strings.Split(s, "\n")
	lines := make([]rawLine, len(raw))
	for i, l := range raw {
		trimmed := strings.TrimFunc(l, unicode.IsSpace)
		if trimmed == "" {
			continue
		}
		leftTrimmed := strings.TrimLeftFunc(l, unicode.IsSpace)
		indentPrefix := l[:len(l)-len(leftTrimmed)]
		lines[i] = rawLine{
			text:     trimmed,
			indented: len(indentPrefix) > 0,
			columns:  stringColumns(indentPrefix) + stringColumns(trimmed),
		}
	}
	return lines
}

// runeColumns 返回码点在纯文本硬换行排版中的等宽列宽；
// 将东亚歧义宽度标点（如 “”‘’—…）按 2 列计算，避免低估中文对话行宽度。
func runeColumns(r rune) int {
	if r == '\t' {
		return tabColumns
	}
	if unicode.In(r, unicode.Mn, unicode.Me, unicode.Cf) {
		return 0
	}
	switch width.LookupRune(r).Kind() {
	case width.EastAsianWide, width.EastAsianFullwidth:
		return 2
	case width.EastAsianAmbiguous:
		if !unicode.IsLetter(r) {
			return 2
		}
	}
	return 1
}

func stringColumns(s string) int {
	cols := 0
	for _, r := range s {
		cols += runeColumns(r)
	}
	return cols
}

// shouldJoin 判断第 i 行是否为第 i-1 行的硬换行续行（调用处已保证两行均非空）。
func shouldJoin(lines []rawLine, i int, paraIndented bool) bool {
	prev, cur := lines[i-1], lines[i]
	if cur.indented {
		return false
	}
	if !hasWordChar(prev.text) || !hasWordChar(cur.text) || startsListMarker(cur.text) {
		return false
	}
	if isHeadingLine(prev.text) || isHeadingLine(cur.text) {
		return false
	}
	if prev.columns > maxWrapColumns || cur.columns > maxWrapColumns {
		return false
	}
	if isQuotedDialogueTag(prev.text, cur.text) ||
		endsAbbreviation(strings.TrimRight(prev.text, trailingClosers)) ||
		endsOpeningQuoteAfterColon(prev.text) {
		return true
	}
	if endsStrongSentence(prev.text) {
		// 统一缩进的硬换行文本中，段内某行末尾恰好落句号时，顶格续行仍属于同一段。
		if paraIndented && !cur.indented && nearbyUsesIndent(lines, i-1) && !endsColon(prev.text) && isFullLine(lines, i-1, cur.columns) {
			return true
		}
		return false
	}
	if isFullLine(lines, i-1, cur.columns) {
		return true
	}
	if startsGenuineLowercaseWord(cur.text) && prevEndsLatinContext(prev.text) && !isShortVerseStanza(lines, i-1) {
		return true
	}
	return false
}

// localWrapWidth 估算第 center 行附近的局部硬换行右边界列宽；
// 忽略超过 maxWrapColumns 的单行长段，避免混合排版中网文长段污染硬换行块的宽度基准。
func localWrapWidth(lines []rawLine, center int) int {
	from := max(0, center-reflowWindow)
	to := min(len(lines)-1, center+reflowWindow)
	var widths []int
	for j := from; j <= to; j++ {
		c := lines[j].columns
		if c >= minWrapColumns && c <= maxWrapColumns {
			widths = append(widths, c)
		}
	}
	if len(widths) < 2 {
		return 0
	}
	sort.Sort(sort.Reverse(sort.IntSlice(widths)))
	idx := (len(widths) - 1) / wrapOutlierShare
	return widths[idx]
}

// nearbyUsesIndent 判断附近窗口内是否至少存在两行带首行缩进的非空行。
func nearbyUsesIndent(lines []rawLine, center int) bool {
	from := max(0, center-reflowWindow)
	to := min(len(lines)-1, center+reflowWindow)
	count := 0
	for j := from; j <= to; j++ {
		if lines[j].text != "" && lines[j].indented {
			count++
			if count >= 2 {
				return true
			}
		}
	}
	return false
}

// isFullLine 判断 prevIdx 行是否已接近局部硬换行右边界，且下一行宽度也处于同一折行尺度内。
func isFullLine(lines []rawLine, prevIdx, nextCols int) bool {
	w := localWrapWidth(lines, prevIdx)
	if w < minWrapColumns {
		return false
	}
	return float64(lines[prevIdx].columns) >= fullLineRatio*float64(w) &&
		float64(nextCols) <= maxJoinRatio*float64(w)
}

// isShortVerseStanza 识别连续 3 行以上且每行均短于 minWrapColumns 的诗歌或短行列表块。
func isShortVerseStanza(lines []rawLine, idx int) bool {
	start := idx
	for start > 0 && lines[start-1].text != "" {
		start--
	}
	end := idx
	for end+1 < len(lines) && lines[end+1].text != "" {
		end++
	}
	if end-start+1 < 3 {
		return false
	}
	for j := start; j <= end; j++ {
		if lines[j].columns >= minWrapColumns {
			return false
		}
	}
	return true
}

func endsColon(s string) bool {
	if s == "" {
		return false
	}
	s = strings.TrimRight(s, trailingClosers)
	if s == "" {
		return false
	}
	r, _ := utf8.DecodeLastRuneInString(s)
	return r == ':' || r == '：'
}

// endsOpeningQuoteAfterColon 识别中文/外文冒号后紧跟开引号换行（如 `说道：“\n100块`），避免把刚起头的引语拆开。
func endsOpeningQuoteAfterColon(s string) bool {
	if s == "" {
		return false
	}
	last, _ := utf8.DecodeLastRuneInString(s)
	if last != '“' && last != '‘' && last != '「' && last != '『' && last != '«' {
		return false
	}
	trimmed := strings.TrimRight(s, trailingClosers)
	if trimmed == "" {
		return false
	}
	r, _ := utf8.DecodeLastRuneInString(trimmed)
	return r == ':' || r == '：'
}

// endsStrongSentence 判断行尾是否出现强句末标点。
// 先剥离闭合引号/右括号及其内侧空白（如法语 « Je viendrai. »），排除省略号（... / …）、英文常见缩写及冒号后开引号刚起头的情况。
func endsStrongSentence(s string) bool {
	if s == "" || endsOpeningQuoteAfterColon(s) {
		return false
	}
	trimmed := strings.TrimRightFunc(s, func(r rune) bool {
		return unicode.IsSpace(r) || strings.ContainsRune(trailingClosers, r)
	})
	if trimmed == "" || strings.HasSuffix(trimmed, "...") || endsAbbreviation(trimmed) {
		return false
	}
	r, _ := utf8.DecodeLastRuneInString(trimmed)
	return strings.ContainsRune(strongSentenceEnders, r)
}

// endsAbbreviation 识别行尾常见的英文缩写（如 Mr.、Dr.、e.g.）或人名首字母缩写（如 J.）。
func endsAbbreviation(s string) bool {
	if !strings.HasSuffix(s, ".") {
		return false
	}
	cut := strings.LastIndexAny(s, " \t([{\"“‘")
	token := s
	if cut >= 0 {
		token = s[cut+1:]
	}
	if commonAbbreviations[strings.ToLower(token)] {
		return true
	}
	if len(token) == 2 && token[0] >= 'A' && token[0] <= 'Z' && token[1] == '.' && cut > 0 {
		return true
	}
	return false
}

// isQuotedDialogueTag 识别引号感叹/问句后紧跟小写对话引导词（如 `"Wait!"\nshe cried`）。
func isQuotedDialogueTag(prev, cur string) bool {
	if !startsGenuineLowercaseWord(cur) {
		return false
	}
	last, _ := utf8.DecodeLastRuneInString(prev)
	if !strings.ContainsRune(quoteClosers, last) {
		return false
	}
	trimmed := strings.TrimRight(prev, quoteClosers)
	if trimmed == "" {
		return false
	}
	endRune, _ := utf8.DecodeLastRuneInString(trimmed)
	return endRune == '!' || endRune == '?' || endRune == '！' || endRune == '？'
}

// startsGenuineLowercaseWord 确认行首为全小写单词（排除 iPhone、iPad、macOS、eBay 等混排专有名词）。
func startsGenuineLowercaseWord(s string) bool {
	r, _ := utf8.DecodeRuneInString(s)
	if r == utf8.RuneError || !unicode.IsLower(r) {
		return false
	}
	for _, ch := range s {
		if unicode.IsSpace(ch) || !unicode.IsLetter(ch) {
			break
		}
		if unicode.IsUpper(ch) {
			return false
		}
	}
	return true
}

func prevEndsLatinContext(s string) bool {
	r, _ := utf8.DecodeLastRuneInString(s)
	if r == utf8.RuneError {
		return false
	}
	return (r < utf8.RuneSelf && (unicode.IsLetter(r) || strings.ContainsRune(",;-'\"", r))) ||
		strings.ContainsRune("—…”’", r)
}

// isHeadingLine 识别中英文独立章节标题，避免无句号的长标题被误拼入下一段正文。
func isHeadingLine(s string) bool {
	if s == "" || endsStrongSentence(s) {
		return false
	}
	if isChineseHeading(s) {
		return true
	}
	if stringColumns(s) > 100 {
		return false
	}
	lower := strings.ToLower(s)
	for _, prefix := range []string{"chapter ", "book ", "part ", "act ", "scene ", "section "} {
		if strings.HasPrefix(lower, prefix) {
			return true
		}
	}
	if lower == "prologue" || lower == "epilogue" || lower == "preface" || lower == "afterword" {
		return true
	}
	letters, hasLower := 0, false
	for _, r := range s {
		if !unicode.IsLetter(r) {
			continue
		}
		if r >= utf8.RuneSelf || unicode.IsLower(r) {
			hasLower = true
			break
		}
		letters++
	}
	return letters >= 4 && !hasLower
}

func isChineseHeading(s string) bool {
	for _, p := range []string{"序章", "楔子", "引子", "尾声", "番外", "前言", "后记"} {
		if strings.HasPrefix(s, p) {
			rest := s[len(p):]
			if rest == "" {
				return true
			}
			r, _ := utf8.DecodeRuneInString(rest)
			return unicode.IsSpace(r) || strings.ContainsRune("：:、—-·（(", r)
		}
	}
	if !strings.HasPrefix(s, "第") {
		return false
	}
	rest := s[len("第"):]
	numCount := 0
	for len(rest) > 0 {
		r, size := utf8.DecodeRuneInString(rest)
		if strings.ContainsRune("零〇一二三四五六七八九十百千万两0123456789", r) {
			numCount++
			rest = rest[size:]
			continue
		}
		if numCount >= 1 && numCount <= 10 && strings.ContainsRune("章节回卷部篇幕集季", r) {
			after := rest[size:]
			if after == "" {
				return true
			}
			ar, _ := utf8.DecodeRuneInString(after)
			return unicode.IsSpace(ar) || strings.ContainsRune("：:、—-·（(", ar)
		}
		return false
	}
	return false
}

// hasWordChar 过滤纯符号分隔线（如古登堡页眉 "----" 或 "***"），避免将其拼入正文。
func hasWordChar(s string) bool {
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			return true
		}
	}
	return false
}

// startsListMarker 识别无序项、带圈序号、括号编号、数字编号及单字母列表项（如 "a. "、"b) "）。
func startsListMarker(s string) bool {
	for _, prefix := range []string{"- ", "* ", "+ ", "• ", "· "} {
		if strings.HasPrefix(s, prefix) {
			return true
		}
	}
	first, _ := utf8.DecodeRuneInString(s)
	if (first >= 0x2460 && first <= 0x24FF) || (first >= 0x2776 && first <= 0x2793) {
		return true
	}
	if strings.HasPrefix(s, "(") || strings.HasPrefix(s, "（") {
		_, sz := utf8.DecodeRuneInString(s)
		rest := s[sz:]
		if end := strings.IndexAny(rest, ")）"); end >= 1 && end <= 4 {
			return true
		}
	}
	if len(s) >= 2 && ((s[0] >= 'a' && s[0] <= 'z') || (s[0] >= 'A' && s[0] <= 'Z')) {
		rest := s[1:]
		if strings.HasPrefix(rest, ". ") || strings.HasPrefix(rest, ") ") || strings.HasPrefix(rest, "．") {
			return true
		}
	}
	digits := 0
	for digits < len(s) && s[digits] >= '0' && s[digits] <= '9' {
		digits++
	}
	if digits >= 1 && digits <= 3 {
		rest := s[digits:]
		return strings.HasPrefix(rest, ". ") ||
			strings.HasPrefix(rest, ") ") ||
			strings.HasPrefix(rest, "、") ||
			strings.HasPrefix(rest, "．")
	}
	return false
}

func containsCJK(s string) bool {
	for _, r := range s {
		if unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Hangul) {
			return true
		}
	}
	return false
}

func isWideJoinRune(r rune, cjkContext bool) bool {
	switch width.LookupRune(r).Kind() {
	case width.EastAsianWide, width.EastAsianFullwidth:
		return true
	case width.EastAsianAmbiguous:
		return cjkContext && !unicode.IsLetter(r)
	}
	return false
}

// joinSeparator 返回拼接两行续行时的连接符：开引号/左括号后、中日韩全角及中文语境歧义标点边界、
// 英文无空格破折号与连字符折行均直接拼接，其余西文补一个空格。
func joinSeparator(prev, next string) string {
	if prev == "" || next == "" {
		return ""
	}
	lastRune, lastSize := utf8.DecodeLastRuneInString(prev)
	firstRune, _ := utf8.DecodeRuneInString(next)
	if strings.ContainsRune(openingPairs, lastRune) {
		return ""
	}
	cjkContext := containsCJK(prev) || containsCJK(next)
	if isWideJoinRune(lastRune, cjkContext) || isWideJoinRune(firstRune, cjkContext) {
		return ""
	}
	if lastRune == '—' && len(prev) > lastSize {
		beforeDash, _ := utf8.DecodeLastRuneInString(prev[:len(prev)-lastSize])
		if !unicode.IsSpace(beforeDash) {
			return ""
		}
	}
	if lastRune == '-' && len(prev) > lastSize {
		beforeHyphen, _ := utf8.DecodeLastRuneInString(prev[:len(prev)-lastSize])
		if unicode.IsLetter(beforeHyphen) {
			return ""
		}
	}
	return " "
}
