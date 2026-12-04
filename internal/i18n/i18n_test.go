// Copyright (c) 2026 HalKlein.
// SPDX-License-Identifier: MIT
//
// 作者：HalKlein
// 文件职责：原生界面各语言词条的完整性检查。

package i18n

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strconv"
	"testing"
	"unicode"
)

// TestNativeCatalogsComplete 从界面源码的字符串字面量收集中文键，检查各语言词典是否齐全。
// 固定的进程和托盘标识不参与翻译；注释不会作为界面文案收集。
func TestNativeCatalogsComplete(t *testing.T) {
	paths, err := filepath.Glob("../app/*.go")
	if err != nil {
		t.Fatal(err)
	}
	keys := map[string]bool{}
	for _, path := range paths {
		if filepath.Ext(path) != ".go" || len(path) > 8 && path[len(path)-8:] == "_test.go" {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(f, func(n ast.Node) bool {
			if lit, ok := n.(*ast.BasicLit); ok && lit.Kind == token.STRING {
				key, _ := strconv.Unquote(lit.Value)
				for _, r := range key {
					if unicode.Is(unicode.Han, r) {
						keys[key] = true
						break
					}
				}
			}
			return true
		})
	}
	delete(keys, "拾页 · Leafhush")
	delete(keys, "Leafhush · 拾页") // 固定进程名和托盘标识不随界面语言变化。
	for _, lang := range Languages {
		for key := range keys {
			if catalogs[lang.Code][key] == "" {
				t.Errorf("%s missing %q", lang.Code, key)
			}
		}
	}
}
