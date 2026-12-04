// Copyright (c) 2026 HalKlein.
// SPDX-License-Identifier: MIT
//
// 作者：HalKlein
// 文件职责：版本比较、HTTP 结果与取消请求检查。

package update

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestVersions 覆盖数字版本比较、同核心版本正式版升级及非法版本拒绝。
func TestVersions(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{{"v0.10.0", "0.9.0", true}, {"v1.0.0", "1.0.0-beta", true}, {"1.0.0-beta", "1.0.0", false}, {"0.1.0", "0.1.0", false}, {"1.0.1", "2.0.0", false}} {
		got, err := Newer(c.a, c.b)
		if err != nil || got != c.want {
			t.Fatal(c, got, err)
		}
	}
	if _, err := Newer("latest", "1.0.0"); err == nil {
		t.Fatal("accepted invalid version")
	}
}

// TestGitHubResponseAndCancellation 使用本地 HTTP 服务验证请求标识、更新结果与取消行为。
func TestGitHubResponseAndCancellation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") == "" {
			t.Error("missing user agent")
		}
		w.Write([]byte(`{"tag_name":"v0.2.0","html_url":"https://github.com/HalKlein/Leafhush/releases/tag/v0.2.0"}`))
	}))
	defer server.Close()
	c := &Client{HTTP: server.Client(), Endpoint: server.URL}
	result, err := c.Check(context.Background(), "0.1.0")
	if err != nil || !result.Available {
		t.Fatal(result, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err = c.Check(ctx, "0.1.0"); err == nil {
		t.Fatal("cancellation ignored")
	}
}

// TestNoReleaseYet 确认首次发布前的 404 被表示为无正式版本，而不是检查失败。
func TestNoReleaseYet(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	defer server.Close()
	result, err := (&Client{server.Client(), server.URL}).Check(context.Background(), "0.1.0")
	if err != nil || !result.NoRelease {
		t.Fatal(result, err)
	}
}
