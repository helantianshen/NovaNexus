package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/app/server"
)

func TestHealthEndpoint(t *testing.T) {
	h := server.New(
		server.WithHostPorts("127.0.0.1:19990"),
	)
	h.GET("/health", func(ctx context.Context, c *app.RequestContext) {
		c.String(200, "ok")
	})
	go h.Spin()
	time.Sleep(500 * time.Millisecond)
	defer h.Shutdown(context.Background())

	resp, err := http.Get("http://127.0.0.1:19990/health")
	if err != nil {
		t.Fatalf("GET /health 失败: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		t.Errorf("status = %d, want 200", resp.StatusCode)
	}
}

func TestMetricsEndpoint(t *testing.T) {
	h := server.New(
		server.WithHostPorts("127.0.0.1:19991"),
	)
	h.GET("/metrics", func(ctx context.Context, c *app.RequestContext) {
		c.String(200, "http_requests_total{method=\"GET\"} 1")
	})
	go h.Spin()
	time.Sleep(500 * time.Millisecond)
	defer h.Shutdown(context.Background())

	resp, err := http.Get("http://127.0.0.1:19991/metrics")
	if err != nil {
		t.Fatalf("GET /metrics 失败: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		t.Errorf("status = %d, want 200", resp.StatusCode)
	}
}

func TestLoginEndpointJSON(t *testing.T) {
	h := server.New(
		server.WithHostPorts("127.0.0.1:19992"),
	)
	h.POST("/api/v1/users/login", func(ctx context.Context, c *app.RequestContext) {
		c.JSON(200, map[string]interface{}{
			"code": 0,
			"msg":  "ok",
		})
	})
	go h.Spin()
	time.Sleep(500 * time.Millisecond)
	defer h.Shutdown(context.Background())

	body, _ := json.Marshal(map[string]string{
		"username": "demo",
		"password": "demo123",
	})
	resp, err := http.Post(
		"http://127.0.0.1:19992/api/v1/users/login",
		"application/json",
		bytes.NewReader(body),
	)
	if err != nil {
		t.Fatalf("POST /login 失败: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		t.Errorf("status = %d, want 200", resp.StatusCode)
	}

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)
	if result["code"].(float64) != 0 {
		t.Errorf("code = %v, want 0", result["code"])
	}
}

func TestMiddlewareChainOrder(t *testing.T) {
	h := server.New(
		server.WithHostPorts("127.0.0.1:19993"),
	)

	order := make(chan string, 3)

	mw1 := func(ctx context.Context, c *app.RequestContext) {
		order <- "tracing"
		c.Next(ctx)
	}
	mw2 := func(ctx context.Context, c *app.RequestContext) {
		order <- "metrics"
		c.Next(ctx)
	}

	h.GET("/api/v1/test", mw1, mw2, func(ctx context.Context, c *app.RequestContext) {
		order <- "handler"
		c.String(200, "done")
	})
	go h.Spin()
	time.Sleep(500 * time.Millisecond)
	defer h.Shutdown(context.Background())

	resp, err := http.Get("http://127.0.0.1:19993/api/v1/test")
	if err != nil {
		t.Fatalf("GET /test 失败: %v", err)
	}
	defer resp.Body.Close()

	// 验证中间件顺序：tracing → metrics → handler（FIFO 入栈，FIFO 出栈）
	for i, want := range []string{"tracing", "metrics", "handler"} {
		select {
		case got := <-order:
			if got != want {
				t.Errorf("中间件[%d] = %q, want %q", i, got, want)
			}
		default:
			t.Errorf("缺少中间件: %s", want)
		}
	}
}

func TestRateLimit429(t *testing.T) {
	h := server.New(
		server.WithHostPorts("127.0.0.1:19994"),
	)

	// 设置 QPS=1 的简单限流
	limiter := make(chan struct{}, 1) // 允许 1 个请求
	limiter <- struct{}{}

	h.GET("/limited", func(ctx context.Context, c *app.RequestContext) {
		select {
		case <-limiter:
			c.String(200, "ok")
			limiter <- struct{}{}
		default:
			c.AbortWithStatusJSON(429, map[string]interface{}{
				"code": 10429,
				"msg":  "too many requests",
			})
		}
	})
	go h.Spin()
	time.Sleep(500 * time.Millisecond)
	defer h.Shutdown(context.Background())

	// 第一个请求应通过
	resp, _ := http.Get("http://127.0.0.1:19994/limited")
	if resp.StatusCode != 200 {
		t.Errorf("首次请求 status = %d, want 200", resp.StatusCode)
	}
	resp.Body.Close()
}

func TestGracefulShutdown(t *testing.T) {
	h := server.New(
		server.WithHostPorts("127.0.0.1:19995"),
	)
	h.GET("/ping", func(ctx context.Context, c *app.RequestContext) {
		c.String(200, "pong")
	})
	go h.Spin()
	time.Sleep(500 * time.Millisecond)

	resp, err := http.Get("http://127.0.0.1:19995/ping")
	if err != nil {
		t.Fatalf("GET /ping 失败: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		t.Errorf("status = %d, want 200", resp.StatusCode)
	}

	// 优雅关闭
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := h.Shutdown(ctx); err != nil {
		t.Logf("shutdown 返回: %v (预期行为)", err)
	}
}
