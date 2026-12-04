// Copyright (c) 2026 HalKlein.
// SPDX-License-Identifier: MIT
//
// 作者：HalKlein
// 文件职责：应用入口、单实例互斥与命令行路径转发。

// Command leafhush 启动拾页阅读器并协调单实例与原生应用生命周期。
package main

import (
	"crypto/sha256"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/HalKlein/Leafhush/internal/app"
	"github.com/HalKlein/Leafhush/internal/library"
	"github.com/HalKlein/Leafhush/internal/update"
	"github.com/egoist/mygo"
)

// main 在原生消息循环启动前打开书架，并注册第二实例参数转发回调。
func main() {
	dataDir := flag.String("data-dir", "", "use an isolated library directory")
	version := flag.Bool("version", false, "print version and exit")
	flag.Parse()
	if *version {
		fmt.Printf("Leafhush %s (%s)\n", update.Version, update.Commit)
		return
	}
	store, err := library.Open(*dataDir)
	if err != nil {
		log.Fatal(err)
	}
	name := "Leafhush"
	if *dataDir != "" {
		// 独立书架使用独立实例名，便于测试而不唤起或修改用户默认书架。
		sum := sha256.Sum256([]byte(store.Root))
		name = fmt.Sprintf("Leafhush-%x", sum[:5])
	}
	mygo.App.SetName(name)
	mygo.App.SetPath(mygo.PathUserData, store.Root)
	if !mygo.App.RequestSingleInstanceLock() {
		return
	}
	a := app.New(store)
	mygo.App.OnSecondInstance(func(args []string, workingDir string) {
		// 相对路径以第二个实例的工作目录解析，跳过 --data-dir 参数值。
		var paths []string
		skip := false
		for _, argument := range args {
			if skip {
				skip = false
				continue
			}
			if argument == "--data-dir" || argument == "-data-dir" {
				skip = true
				continue
			}
			if len(argument) > 0 && argument[0] == '-' {
				continue
			}
			if !filepath.IsAbs(argument) {
				argument = filepath.Join(workingDir, argument)
			}
			if info, err := os.Stat(argument); err == nil && (info.IsDir() || library.Supported(argument)) {
				paths = append(paths, argument)
			}
		}
		a.ImportArguments(paths)
	})
	mygo.App.WhenReady(func() { a.Ready(flag.Args()) })
	if err = mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
