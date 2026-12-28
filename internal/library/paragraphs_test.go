// Copyright (c) 2026 HalKlein.
// SPDX-License-Identifier: MIT
//
// 作者：HalKlein
// 文件职责：硬换行 TXT 自然段拼合与混合排版边界测试。

package library

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestReflowParagraphs 覆盖古登堡英文、中文硬换行、一段一行网文、混合排版、章题、列表、自由诗、引号与缩写边界。
func TestReflowParagraphs(t *testing.T) {
	gutenbergLF := strings.Join([]string{
		"It was the best of times, it was the worst of times, it was the age of",
		"wisdom, it was the age of foolishness, it was the epoch of belief, it",
		"was the epoch of incredulity, it was the season of Light, it was the",
		"season of Darkness.",
		"",
		"There were a king with a large jaw and a queen with a plain face, on the",
		"throne of England; there were a king with a large jaw and a queen with",
		"a fair face, on the throne of France.",
	}, "\n")
	gutenbergWant := strings.Join([]string{
		strings.Join([]string{
			"It was the best of times, it was the worst of times, it was the age of",
			"wisdom, it was the age of foolishness, it was the epoch of belief, it",
			"was the epoch of incredulity, it was the season of Light, it was the",
			"season of Darkness.",
		}, " "),
		strings.Join([]string{
			"There were a king with a large jaw and a queen with a plain face, on the",
			"throne of England; there were a king with a large jaw and a queen with",
			"a fair face, on the throne of France.",
		}, " "),
	}, "\n")

	cjkHardWrapped := strings.Join([]string{
		"　　那是一个寒冷的冬夜，北风呼啸着掠过空旷的街道，路灯在风雪中摇曳着微",
		"弱的黄光，远处的钟楼刚刚敲响了午夜十二下，整座城市仿佛都已经沉入深深的",
		"睡梦之中。",
		"　　他紧了紧身上的旧大衣，把冻得通红的双手揣进口袋，沿着结冰的石板路一",
		"步一步朝车站走去。",
	}, "\n")
	cjkHardWrappedWant := strings.Join([]string{
		"那是一个寒冷的冬夜，北风呼啸着掠过空旷的街道，路灯在风雪中摇曳着微弱的黄光，远处的钟楼刚刚敲响了午夜十二下，整座城市仿佛都已经沉入深深的睡梦之中。",
		"他紧了紧身上的旧大衣，把冻得通红的双手揣进口袋，沿着结冰的石板路一步一步朝车站走去。",
	}, "\n")

	webNovel := strings.Join([]string{
		"　　推开门的时候，雨刚好停了。",
		"屋檐上的水珠一滴一滴落在青石板上，发出清脆的声响，空气里带着泥土和青草混合的气息，让人精神一振。",
		"　　“你终于回来了。”她放下手里的书，抬头笑了笑。",
		"“路上耽搁了一会儿。”",
	}, "\n")
	webNovelWant := strings.Join([]string{
		"推开门的时候，雨刚好停了。",
		"屋檐上的水珠一滴一滴落在青石板上，发出清脆的声响，空气里带着泥土和青草混合的气息，让人精神一振。",
		"“你终于回来了。”她放下手里的书，抬头笑了笑。",
		"“路上耽搁了一会儿。”",
	}, "\n")

	longWebPara := strings.Repeat("这是一段超过一百六十列的一段一行网文长段落，用来测试混合排版时不会干扰相邻英文硬换行块的局部宽度估算，", 3) + "到此结束。"
	mixed := strings.Join([]string{
		"　　第一章",
		"他推开门，外面下着雨。",
		longWebPara,
		"----------------------------------------------------------------------",
		"It was the best of times, it was the worst of times, it was the age of",
		"wisdom, it was the age of foolishness, it was the epoch of incredulity.",
		"",
		"There were a king with a large jaw.",
		"手机终于充满电了。",
		"iPhone 的待机表现还算稳定。",
		"　　“走吧。”她说。",
	}, "\n")
	mixedWant := strings.Join([]string{
		"第一章",
		"他推开门，外面下着雨。",
		longWebPara,
		"----------------------------------------------------------------------",
		"It was the best of times, it was the worst of times, it was the age of wisdom, it was the age of foolishness, it was the epoch of incredulity.",
		"There were a king with a large jaw.",
		"手机终于充满电了。",
		"iPhone 的待机表现还算稳定。",
		"“走吧。”她说。",
	}, "\n")

	poem := strings.Join([]string{
		"Tyger Tyger, burning bright,",
		"In the forests of the night;",
		"What immortal hand or eye,",
		"Could frame thy fearful symmetry?",
	}, "\n")

	lowercaseVerse := strings.Join([]string{
		"so much depends",
		"upon",
		"a red wheel",
		"barrow",
	}, "\n")

	chapterAndProse := strings.Join([]string{
		"CHAPTER I",
		"It was the best of times, it was the worst of times, it was the age of",
		"wisdom, it was the age of foolishness, it was the epoch of belief, it",
		"was the epoch of incredulity.",
	}, "\n")
	chapterAndProseWant := strings.Join([]string{
		"CHAPTER I",
		"It was the best of times, it was the worst of times, it was the age of wisdom, it was the age of foolishness, it was the epoch of belief, it was the epoch of incredulity.",
	}, "\n")

	longCNHeading := strings.Join([]string{
		"第一百二十八章 风雪夜归人，旧城钟声敲响午夜十二下（上）",
		"北风呼啸着掠过空旷的街道，路灯在风雪中摇曳着微弱的黄光。",
		"他紧了紧身上的旧大衣，沿着结冰的石板路一步一步朝车站走去。",
	}, "\n")

	longENHeading := strings.Join([]string{
		"CHAPTER XII. THE STRANGE ADVENTURE OF THE MAN IN THE IRON MASK",
		"The morning broke cold and grey over the ramparts of the Bastille as the",
		"guards changed their watch at dawn.",
	}, "\n")
	longENHeadingWant := strings.Join([]string{
		"CHAPTER XII. THE STRANGE ADVENTURE OF THE MAN IN THE IRON MASK",
		"The morning broke cold and grey over the ramparts of the Bastille as the guards changed their watch at dawn.",
	}, "\n")

	alphaList := strings.Join([]string{
		"请选择下列正确的说法",
		"a. 第一项说明内容",
		"b. 第二项说明内容",
	}, "\n")

	colonDialogue := strings.Join([]string{
		"他站在走廊尽头的窗前沉默了许久，转身看着身后气喘吁吁赶来的众人缓缓说道：",
		"“今天的事情谁也不要再提了，大家各自回去休息吧，明天一早还要继续赶路呢。”",
	}, "\n")

	cjkIndentedMidPeriod := strings.Join([]string{
		"　　那是一个寒冷的冬夜，北风呼啸着掠过空旷的街道，路灯在风雪中摇曳着。",
		"远处的钟楼刚刚敲响了午夜十二下，整座城市仿佛都已经沉入深深的睡梦之中。",
		"　　他紧了紧身上的旧大衣，沿着结冰的石板路一步一步朝车站走去。",
	}, "\n")
	cjkIndentedMidPeriodWant := strings.Join([]string{
		"那是一个寒冷的冬夜，北风呼啸着掠过空旷的街道，路灯在风雪中摇曳着。远处的钟楼刚刚敲响了午夜十二下，整座城市仿佛都已经沉入深深的睡梦之中。",
		"他紧了紧身上的旧大衣，沿着结冰的石板路一步一步朝车站走去。",
	}, "\n")

	cjkDenseDialogue := strings.Join([]string{
		"　　今天天气真好，我们早早收拾好行李，准备一起去火车站赶早上第一班列车离开这里。",
		"　　“……”他说——“……”她说——“……”他叹了口气——“那好吧，我们现在就",
		"一起去车站吧，路上记得多穿一件外套以免着凉。”",
	}, "\n")
	cjkDenseDialogueWant := strings.Join([]string{
		"今天天气真好，我们早早收拾好行李，准备一起去火车站赶早上第一班列车离开这里。",
		"“……”他说——“……”她说——“……”他叹了口气——“那好吧，我们现在就一起去车站吧，路上记得多穿一件外套以免着凉。”",
	}, "\n")

	cases := []struct {
		name string
		in   string
		want string
	}{
		{"gutenberg_lf", gutenbergLF, gutenbergWant},
		{"gutenberg_crlf", strings.ReplaceAll(gutenbergLF, "\n", "\r\n"), gutenbergWant},
		{"cjk_hard_wrapped", cjkHardWrapped, cjkHardWrappedWant},
		{"web_novel_one_line_per_para", webNovel, webNovelWant},
		{"mixed_styles_in_one_book", mixed, mixedWant},
		{"poetry_short_lines", poem, poem},
		{"lowercase_free_verse", lowercaseVerse, lowercaseVerse},
		{"chapter_heading_before_prose", chapterAndProse, chapterAndProseWant},
		{"long_chinese_heading", longCNHeading, longCNHeading},
		{"long_english_heading", longENHeading, longENHeadingWant},
		{"short_heading_before_mixed_case_brand", "第一章 移动设备续航实测\niPhone 的待机表现还算稳定。", "第一章 移动设备续航实测\niPhone 的待机表现还算稳定。"},
		{"alpha_list_items", alphaList, alphaList},
		{"colon_ending_before_dialogue", colonDialogue, colonDialogue},
		{"short_unterminated_lowercase_continuation", "He said that the\nrain would stop.", "He said that the rain would stop."},
		{"possessive_apostrophe_and_mid_sentence_quote", "The court voted to protect the citizens'\nrights under law.", "The court voted to protect the citizens' rights under law."},
		{"cjk_mid_sentence_quote_continuation", "他在文档中反复强调了所谓“硬换行”并仔细核对了各种边界条件以及“混合排版”\n的处理边界和在各种不同阅读环境下面对长短段落时候的最终实际表现效果与体验。\n她问：“真的吗？”\n他点头笑了笑。", "他在文档中反复强调了所谓“硬换行”并仔细核对了各种边界条件以及“混合排版”的处理边界和在各种不同阅读环境下面对长短段落时候的最终实际表现效果与体验。\n她问：“真的吗？”\n他点头笑了笑。"},
		{"semicolon_continuation", "There were a king with a large jaw and a queen with a plain face;\nthere were a king with a large jaw and a queen with a fair face.", "There were a king with a large jaw and a queen with a plain face; there were a king with a large jaw and a queen with a fair face."},
		{"em_dash_continuation", "He looked everywhere in the study for the missing brass key—\nunder the oak table, behind the bookshelves, and inside his coat.", "He looked everywhere in the study for the missing brass key—under the oak table, behind the bookshelves, and inside his coat."},
		{"quoted_exclamation_dialogue_tag", "\"Wait for me at the corner of the bridge before the bell rings!\"\nshe cried, running down the wet stone steps into the evening rain.", "\"Wait for me at the corner of the bridge before the bell rings!\" she cried, running down the wet stone steps into the evening rain."},
		{"english_abbreviation_mr", "At last we met our old friend Mr.\nLorry outside the bank building.", "At last we met our old friend Mr. Lorry outside the bank building."},
		{"english_abbreviation_eg", "Fruits rich in natural vitamin C, e.g.\noranges, lemons, and fresh berries.", "Fruits rich in natural vitamin C, e.g. oranges, lemons, and fresh berries."},
		{"cjk_indented_mid_period", cjkIndentedMidPeriod, cjkIndentedMidPeriodWant},
		{"cjk_adjacent_quotes_no_space", "　　他在文档中反复强调了所谓“硬换行”与“混合排版”\n“按段分页”等核心特性在窄阅读条上的实际表现与阅读体验。", "他在文档中反复强调了所谓“硬换行”与“混合排版”“按段分页”等核心特性在窄阅读条上的实际表现与阅读体验。"},
		{"cjk_open_quote_before_digits_no_space", "　　他看着账单上的数字惊讶地抬起头对柜台后面的店员大声说道：“\n100块都不给我找零吗？”说完转身走了。", "他看着账单上的数字惊讶地抬起头对柜台后面的店员大声说道：“100块都不给我找零吗？”说完转身走了。"},
		{"cjk_dense_dialogue_full_line", cjkDenseDialogue, cjkDenseDialogueWant},
		{"french_guillemet_close_split", "Il répondit tranquillement à son ami devant la porte : «Je viendrai.»\nLe lendemain matin, la pluie tombait sur les toits gris de Paris.", "Il répondit tranquillement à son ami devant la porte : «Je viendrai.»\nLe lendemain matin, la pluie tombait sur les toits gris de Paris."},
		{"german_quote_close_split", "Er sah aus dem Fenster auf die dunkle Straße und sagte: „Ich komme.“\nDraußen wehte ein kalter Wind über den verlassenen Marktplatz.", "Er sah aus dem Fenster auf die dunkle Straße und sagte: „Ich komme.“\nDraußen wehte ein kalter Wind über den verlassenen Marktplatz."},
		{"chinese_tilde_sentence_end_split", "她站在门口朝众人挥了挥手笑着喊道：“大家明天早上八点准时在车站见啦～”\n他点了点头没有说话，转身走进了夜色之中。", "她站在门口朝众人挥了挥手笑着喊道：“大家明天早上八点准时在车站见啦～”\n他点了点头没有说话，转身走进了夜色之中。"},
		{"ascii_ellipsis_continuation", "He looked everywhere in the study for the missing brass key...\nunder the oak table, behind the bookshelves, and inside his coat.", "He looked everywhere in the study for the missing brass key... under the oak table, behind the bookshelves, and inside his coat."},
		{"unicode_ellipsis_lowercase_continuation", "He paused and whispered…\nthat the rain would stop.", "He paused and whispered… that the rain would stop."},
		{"french_spaced_guillemet_close_split", "Il répondit tranquillement à son ami devant la porte : « Je viendrai. »\nLe lendemain matin, la pluie tombait sur les toits gris de Paris.", "Il répondit tranquillement à son ami devant la porte : « Je viendrai. »\nLe lendemain matin, la pluie tombait sur les toits gris de Paris."},
		{"british_single_quote_dialogue_tag", "'Wait for me at the corner of the bridge before the bell rings!'\nshe cried into the evening rain.", "'Wait for me at the corner of the bridge before the bell rings!' she cried into the evening rain."},
		{"chinese_line_ending_with_http_acronym", "　　他打开终端仔细检查了刚刚捕获到的内部网络数据包以及完整的HTTP\n请求头信息，很快就在其中发现了导致连接超时的问题所在。", "他打开终端仔细检查了刚刚捕获到的内部网络数据包以及完整的HTTP请求头信息，很快就在其中发现了导致连接超时的问题所在。"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := reflowParagraphs(tc.in)
			if got != tc.want {
				t.Fatalf("reflowParagraphs mismatch:\ngot:\n%s\n\nwant:\n%s", got, tc.want)
			}
		})
	}
}

// TestJoinSeparator 验证西文补空格、中日韩全角与开引号无空格及英文连字符折行保留 "-"。
func TestJoinSeparator(t *testing.T) {
	cases := []struct {
		prev, next, want string
	}{
		{"age of", "wisdom", " "},
		{"下着很大的雨", "幕里", ""},
		{"中文", "English", ""},
		{"English", "中文", ""},
		{"“混合排版”", "“按段分页”", ""},
		{"说道：“", "100块", ""},
		{"brass key—", "under", ""},
		{"inter-", "national", ""},
		{"--", "next", " "},
	}
	for _, tc := range cases {
		if got := joinSeparator(tc.prev, tc.next); got != tc.want {
			t.Fatalf("joinSeparator(%q, %q) = %q, want %q", tc.prev, tc.next, got, tc.want)
		}
	}
}

// TestImportReflowsHardWrappedTXT 验证 TXT 导入流程端到端将硬换行段落拼合为单行自然段。
func TestImportReflowsHardWrappedTXT(t *testing.T) {
	raw := strings.Join([]string{
		"It was the best of times, it was the worst of times, it was the age of",
		"wisdom, it was the age of foolishness, it was the epoch of belief, it",
		"was the epoch of incredulity.",
		"",
		"There were a king with a large jaw and a queen with a plain face, on the",
		"throne of England.",
	}, "\r\n")
	path := filepath.Join(t.TempDir(), "gutenberg.txt")
	if err := os.WriteFile(path, []byte(raw), 0600); err != nil {
		t.Fatal(err)
	}
	book, err := Import(path)
	if err != nil {
		t.Fatal(err)
	}
	paras := strings.Split(book.Text, "\n")
	if len(paras) != 2 {
		t.Fatalf("expected 2 paragraphs, got %d: %q", len(paras), book.Text)
	}
	if !strings.Contains(paras[0], "age of wisdom") || !strings.Contains(paras[1], "on the throne of England.") {
		t.Fatalf("unexpected reflowed paragraphs: %+v", paras)
	}
}
