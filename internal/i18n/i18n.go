// Copyright (c) 2026 HalKlein.
// SPDX-License-Identifier: MIT
//
// 作者：HalKlein
// 文件职责：嵌入语言词典及界面文案回退规则。

// Package i18n 加载嵌入语言词典并提供界面文案回退。
package i18n

import (
	"embed"
	"encoding/json"
	"fmt"
)

//go:embed locales/*.json
var files embed.FS
var catalogs = map[string]map[string]string{}

// Languages 按语言选择器的展示顺序列出支持的语言，名称使用各语言的本名。
var Languages = []struct{ Code, Name string }{{"zh-CN", "简体中文"}, {"zh-TW", "繁體中文"}, {"en", "English"}, {"ja", "日本語"}, {"ko", "한국어"}, {"de", "Deutsch"}, {"fr", "Français"}, {"es", "Español"}}

func init() {
	// 词典随程序嵌入且仅在初始化时写入；缺失或损坏表示构建产物有误，直接报错。
	for _, lang := range Languages {
		data, err := files.ReadFile("locales/" + lang.Code + ".json")
		if err != nil {
			panic(err)
		}
		var catalog map[string]string
		if err = json.Unmarshal(data, &catalog); err != nil {
			panic(err)
		}
		catalogs[lang.Code] = catalog
	}
}

// Text 查找界面文案，依次回退到英语和原始键；可选参数按 fmt.Sprintf 格式填充。
// 书名、作者和正文不经过此函数，以保留用户内容的原始语言。
func Text(language, key string, args ...any) string {
	text := catalogs[language][key]
	if text == "" {
		text = catalogs["en"][key]
	}
	if text == "" {
		text = key
	}
	if len(args) > 0 {
		return fmt.Sprintf(text, args...)
	}
	return text
}
