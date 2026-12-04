package router

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestStaticCacheControlHeaders(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(staticCacheControl("/custom-uploads/"))
	r.GET("/assets/app.js", func(c *gin.Context) { c.String(http.StatusOK, "ok") })
	r.GET("/assets/missing.js", func(c *gin.Context) { c.String(http.StatusNotFound, "not found") })
	r.GET("/custom-uploads/icon.svg", func(c *gin.Context) { c.String(http.StatusOK, "<svg/>") })
	r.GET("/", func(c *gin.Context) { c.String(http.StatusOK, "html") })
	r.GET("/sw.js", func(c *gin.Context) { c.String(http.StatusOK, "sw") })
	r.GET("/api/ping", func(c *gin.Context) { c.String(http.StatusOK, "pong") })

	// 1. 200 /assets/* 应带 immutable 缓存与 nosniff
	w1 := httptest.NewRecorder()
	r.ServeHTTP(w1, httptest.NewRequest(http.MethodGet, "/assets/app.js", nil))
	if !strings.Contains(w1.Header().Get("Cache-Control"), "immutable") {
		t.Fatalf("expected immutable cache-control on 200 asset, got %q", w1.Header().Get("Cache-Control"))
	}

	// 2. 404 /assets/* 绝不能带 immutable 缓存
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, httptest.NewRequest(http.MethodGet, "/assets/missing.js", nil))
	if strings.Contains(w2.Header().Get("Cache-Control"), "immutable") {
		t.Fatalf("404 asset should not receive immutable cache-control, got %q", w2.Header().Get("Cache-Control"))
	}

	// 3. 动态自定义上传目录下的 .svg 应强制带 sandbox CSP 与 nosniff
	w3 := httptest.NewRecorder()
	r.ServeHTTP(w3, httptest.NewRequest(http.MethodGet, "/custom-uploads/icon.svg", nil))
	if !strings.Contains(w3.Header().Get("Content-Security-Policy"), "sandbox") {
		t.Fatalf("expected sandbox CSP on custom upload svg, got %q", w3.Header().Get("Content-Security-Policy"))
	}
	if w3.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("expected nosniff on custom upload svg")
	}

	// 4. 根入口 / 应使用 no-cache（允许 bfcache 且保证重新校验）并附带安全头
	w4 := httptest.NewRecorder()
	r.ServeHTTP(w4, httptest.NewRequest(http.MethodGet, "/", nil))
	ccRoot := w4.Header().Get("Cache-Control")
	if !strings.Contains(ccRoot, "no-cache") || strings.Contains(ccRoot, "no-store") {
		t.Fatalf("expected no-cache without no-store on root index for bfcache, got %q", ccRoot)
	}
	if w4.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("expected nosniff on root")
	}
	if w4.Header().Get("Referrer-Policy") != "strict-origin-when-cross-origin" {
		t.Fatalf("expected strict-origin-when-cross-origin referrer policy, got %q", w4.Header().Get("Referrer-Policy"))
	}
	if w4.Header().Get("X-Frame-Options") != "SAMEORIGIN" {
		t.Fatalf("expected SAMEORIGIN x-frame-options, got %q", w4.Header().Get("X-Frame-Options"))
	}
	if !strings.Contains(w4.Header().Get("Content-Security-Policy"), "frame-ancestors 'self'") {
		t.Fatalf("expected frame-ancestors 'self' CSP on root, got %q", w4.Header().Get("Content-Security-Policy"))
	}
	if w4.Header().Get("Cross-Origin-Opener-Policy") != "same-origin-allow-popups" {
		t.Fatalf("expected COOP same-origin-allow-popups, got %q", w4.Header().Get("Cross-Origin-Opener-Policy"))
	}
	if !strings.Contains(w4.Header().Get("Permissions-Policy"), "camera=()") {
		t.Fatalf("expected Permissions-Policy on root, got %q", w4.Header().Get("Permissions-Policy"))
	}

	// 5. Service Worker kill-switch 仍应保持 no-store + Clear-Site-Data
	w5 := httptest.NewRecorder()
	r.ServeHTTP(w5, httptest.NewRequest(http.MethodGet, "/sw.js", nil))
	if !strings.Contains(w5.Header().Get("Cache-Control"), "no-store") {
		t.Fatalf("expected no-store on /sw.js, got %q", w5.Header().Get("Cache-Control"))
	}
	if w5.Header().Get("Clear-Site-Data") == "" {
		t.Fatalf("expected Clear-Site-Data on /sw.js")
	}

	// 6. API 路由同样带基础安全响应头
	w6 := httptest.NewRecorder()
	r.ServeHTTP(w6, httptest.NewRequest(http.MethodGet, "/api/ping", nil))
	if w6.Header().Get("X-Content-Type-Options") != "nosniff" || w6.Header().Get("X-Frame-Options") != "SAMEORIGIN" {
		t.Fatalf("expected security headers on /api/ping")
	}
}
