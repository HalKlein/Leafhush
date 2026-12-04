// Copyright (c) 2026 HalKlein.
// SPDX-License-Identifier: MIT
//
// 作者：HalKlein
// 文件职责：隔离测试书架中的原生窗口验证入口。

// Command smoke 在隔离书架中验证原生窗口行为，仅供开发使用。
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/HalKlein/Leafhush/internal/app"
	"github.com/HalKlein/Leafhush/internal/library"
	"github.com/egoist/mygo"
)

// main 创建临时书架和公共领域示例文本，验证结束后清理该测试目录。
func main() {
	output := flag.String("output", "test-results/native", "screenshot and report directory")
	flag.Parse()
	absolute, err := filepath.Abs(*output)
	if err != nil {
		panic(err)
	}
	root, err := os.MkdirTemp("", "leafhush-smoke-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(root)
	store, err := library.Open(root)
	if err != nil {
		panic(err)
	}
	_, settings := store.Snapshot()
	settings.AutoCheckUpdates = false
	store.SaveSettings(settings)
	store.Add(library.ImportedBook{Title: "背影", Author: "朱自清", Format: "TXT", Text: strings.Repeat("我与父亲不相见已二年余了，我最不能忘记的是他的背影。", 60)})
	a := app.New(store)
	mygo.App.SetName("Leafhush Smoke")
	mygo.App.SetPath(mygo.PathUserData, root)
	var failed error
	mygo.App.WhenReady(func() { a.Ready(nil); a.Smoke(absolute, func(err error) { failed = err }) })
	if err = mygo.App.Run(); err != nil {
		failed = err
	}
	if failed != nil {
		fmt.Fprintln(os.Stderr, failed)
		os.Exit(1)
	}
	fmt.Println("Native smoke checks passed:", absolute)
}
