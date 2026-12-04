// Copyright (c) 2026 HalKlein.
// SPDX-License-Identifier: MIT
//
// 作者：HalKlein
// 文件职责：GitHub 正式发布查询及版本比较。

// Package update 查询项目的 GitHub 正式发布版本，由用户打开发布页下载更新。
package update

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// ProjectURL 是关于页面使用的项目地址。
const ProjectURL = "https://github.com/HalKlein/Leafhush"

// ReleasesURL 是发布记录入口，同时用于校验 API 返回的下载页面所属项目。
const ReleasesURL = ProjectURL + "/releases"

// APIURL 仅查询最新正式版，不需要用户凭据，也不上传书籍内容。
const APIURL = "https://api.github.com/repos/HalKlein/Leafhush/releases/latest"

// Version 由发布脚本通过链接参数覆盖；默认值供源码运行使用。
var Version = "0.1.2"

// Commit 是构建提交的短哈希；无提交信息的本地构建使用 dev。
var Commit = "dev"

// Release 对应 GitHub API 中供更新界面展示的发布信息。
type Release struct {
	Tag         string    `json:"tag_name"`
	Name        string    `json:"name"`
	URL         string    `json:"html_url"`
	Notes       string    `json:"body"`
	Draft       bool      `json:"draft"`
	Prerelease  bool      `json:"prerelease"`
	PublishedAt time.Time `json:"published_at"`
}

// Result 区分可更新、已有正式版但无需更新、尚无正式版三种状态。
type Result struct {
	Release   Release
	Available bool
	NoRelease bool
}

// Client 封装更新检查的 HTTP 客户端和端点，允许测试替换为本地服务器。
type Client struct {
	HTTP     *http.Client
	Endpoint string
}

// NewClient 创建带 12 秒请求超时的正式发布查询客户端。
func NewClient() *Client {
	return &Client{HTTP: &http.Client{Timeout: 12 * time.Second}, Endpoint: APIURL}
}

// Check 查询并比较最新正式版；支持取消，首次未发布的 404 不作为错误处理。
// 响应体限为 1 MiB，发布页必须指向本项目，防止使用不可信的外部下载地址。
func (c *Client) Check(ctx context.Context, current string) (Result, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.Endpoint, nil)
	if err != nil {
		return Result{}, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "Leafhush/"+Version)
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	response, err := c.HTTP.Do(req)
	if err != nil {
		return Result{}, err
	}
	defer response.Body.Close()
	if response.StatusCode == http.StatusNotFound {
		return Result{NoRelease: true}, nil
	}
	if response.StatusCode == http.StatusForbidden || response.StatusCode == http.StatusTooManyRequests {
		return Result{}, errors.New("GitHub rate limit; try again later")
	}
	if response.StatusCode != http.StatusOK {
		return Result{}, fmt.Errorf("GitHub HTTP %d", response.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(response.Body, 1<<20+1))
	if err != nil {
		return Result{}, err
	}
	if len(b) > 1<<20 {
		return Result{}, errors.New("release response exceeds 1 MB")
	}
	var release Release
	if err = json.Unmarshal(b, &release); err != nil {
		return Result{}, err
	}
	if release.Draft || release.Prerelease {
		return Result{NoRelease: true}, nil
	}
	if !strings.HasPrefix(release.URL, ReleasesURL+"/tag/") {
		return Result{}, errors.New("unexpected release URL")
	}
	newer, err := Newer(release.Tag, current)
	if err != nil {
		return Result{}, err
	}
	return Result{Release: release, Available: newer}, nil
}

// versionNumbers 解析三段数字版本，允许 v 前缀，忽略构建元数据并记录预发布标记。
func versionNumbers(version string) ([3]uint64, bool, error) {
	var numbers [3]uint64
	version = strings.TrimPrefix(strings.TrimSpace(version), "v")
	version = strings.SplitN(version, "+", 2)[0]
	parts := strings.SplitN(version, "-", 2)
	pre := len(parts) > 1
	core := strings.Split(parts[0], ".")
	if len(core) != 3 {
		return numbers, pre, errors.New("version must be major.minor.patch")
	}
	for i, part := range core {
		if part == "" || (len(part) > 1 && part[0] == '0') {
			return numbers, pre, errors.New("invalid version")
		}
		n, err := strconv.ParseUint(part, 10, 32)
		if err != nil {
			return numbers, pre, err
		}
		numbers[i] = n
	}
	return numbers, pre, nil
}

// Newer 比较三段数字版本；核心版本相同时，正式版高于预发布版。
// 此处不比较两个预发布标识的先后；Check 已排除作为候选的预发布版本。
func Newer(candidate, current string) (bool, error) {
	a, ap, err := versionNumbers(candidate)
	if err != nil {
		return false, err
	}
	b, bp, err := versionNumbers(current)
	if err != nil {
		return false, err
	}
	for i := range a {
		if a[i] != b[i] {
			return a[i] > b[i], nil
		}
	}
	return !ap && bp, nil
}
