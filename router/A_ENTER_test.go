package router

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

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
	cspRoot := w4.Header().Get("Content-Security-Policy")
	if !strings.Contains(cspRoot, "frame-ancestors 'self'") || !strings.Contains(cspRoot, "object-src 'none'") || !strings.Contains(cspRoot, "base-uri 'self'") {
		t.Fatalf("expected hardened CSP on root, got %q", cspRoot)
	}
	if w4.Header().Get("Cross-Origin-Opener-Policy") != "same-origin-allow-popups" {
		t.Fatalf("expected COOP same-origin-allow-popups, got %q", w4.Header().Get("Cross-Origin-Opener-Policy"))
	}
	if w4.Header().Get("Cross-Origin-Resource-Policy") != "same-origin" {
		t.Fatalf("expected CORP same-origin, got %q", w4.Header().Get("Cross-Origin-Resource-Policy"))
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

func TestServeIndexHTMLSkipsMissingCustomAssets(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tmpWeb := t.TempDir()
	htmlSrc := `<!DOCTYPE html><html><head><link rel="stylesheet" href="/custom/index.css"></head><body><script defer src="/custom/index.js"></script></body></html>`
	if err := os.WriteFile(filepath.Join(tmpWeb, "index.html"), []byte(htmlSrc), 0644); err != nil {
		t.Fatalf("write index.html: %v", err)
	}

	r := gin.New()
	r.GET("/", serveIndexHTML(tmpWeb))

	// 未提供 custom 文件时应自动剔除标签
	w1 := httptest.NewRecorder()
	r.ServeHTTP(w1, httptest.NewRequest(http.MethodGet, "/", nil))
	if w1.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w1.Code)
	}
	if strings.Contains(w1.Body.String(), "/custom/index.css") || strings.Contains(w1.Body.String(), "/custom/index.js") {
		t.Fatalf("expected missing custom assets to be omitted, got %s", w1.Body.String())
	}

	// 放入 custom/index.css 后应自动保留 CSS 标签
	if err := os.MkdirAll(filepath.Join(tmpWeb, "custom"), 0755); err != nil {
		t.Fatalf("mkdir custom: %v", err)
	}
	if err := os.WriteFile(filepath.Join(tmpWeb, "custom", "index.css"), []byte("body{}"), 0644); err != nil {
		t.Fatalf("write custom css: %v", err)
	}
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, httptest.NewRequest(http.MethodGet, "/", nil))
	if !strings.Contains(w2.Body.String(), "/custom/index.css") || strings.Contains(w2.Body.String(), "/custom/index.js") {
		t.Fatalf("expected only existing custom css to remain, got %s", w2.Body.String())
	}

	// 校验强 ETag 与 If-None-Match 304 协商缓存
	etag := w2.Header().Get("ETag")
	if etag == "" {
		t.Fatalf("expected ETag header on serveIndexHTML response")
	}
	w3 := httptest.NewRecorder()
	req3 := httptest.NewRequest(http.MethodGet, "/", nil)
	req3.Header.Set("If-None-Match", etag)
	r.ServeHTTP(w3, req3)
	if w3.Code != http.StatusNotModified {
		t.Fatalf("expected 304 Not Modified on matching ETag, got %d", w3.Code)
	}
}

func TestUntrustedProxyIgnoresSpoofedXFF(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	if err := r.SetTrustedProxies(nil); err != nil {
		t.Fatalf("SetTrustedProxies(nil): %v", err)
	}
	var gotIP string
	r.GET("/ip", func(c *gin.Context) {
		gotIP = c.ClientIP()
		c.String(http.StatusOK, gotIP)
	})

	req := httptest.NewRequest(http.MethodGet, "/ip", nil)
	req.RemoteAddr = "198.51.100.7:54321"
	req.Header.Set("X-Forwarded-For", "1.2.3.4")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if gotIP != "198.51.100.7" {
		t.Fatalf("expected spoofed XFF ignored, got client IP %q", gotIP)
	}
}

func TestEmbeddedWebFSServing(t *testing.T) {
	gin.SetMode(gin.TestMode)
	customDir := t.TempDir()
	memFS := fstest.MapFS{
		"index.html":        &fstest.MapFile{Data: []byte(`<!DOCTYPE html><html><head><link rel="stylesheet" href="/custom/index.css"></head><body>OK<script defer src="/custom/index.js"></script></body></html>`)},
		"assets/app.js":     &fstest.MapFile{Data: []byte(`console.log("ok")`)},
		"sw.js":                    &fstest.MapFile{Data: []byte(`self.addEventListener("install",()=>{})`)},
		"extension-bridge.js":      &fstest.MapFile{Data: []byte(`window.__ANGE_PANEL_EXT_BRIDGE__=true;`)},
		"ange-panel-extension.zip": &fstest.MapFile{Data: []byte("PK\x03\x04test-zip")},
		"favicon.svg":              &fstest.MapFile{Data: []byte(`<svg xmlns="http://www.w3.org/2000/svg"></svg>`)},
	}

	src := webAssetSource{
		embedFS:    memFS,
		customDirs: []string{customDir},
	}

	r := gin.New()
	r.Use(staticCacheControl("/uploads/"))
	r.GET("/", serveIndexHTMLFromSource(src))
	r.GET("/sw.js", serveSingleWebFile(src, "sw.js"))
	r.GET("/extension-bridge.js", serveSingleWebFile(src, "extension-bridge.js"))
	r.GET("/ange-panel-extension.zip", serveSingleWebFile(src, "ange-panel-extension.zip"))
	r.GET("/favicon.svg", serveSingleWebFile(src, "favicon.svg"))
	mountWebSubDir(r, "/assets", src, "assets")

	// 1. 内嵌 index.html 正常提供，且缺失 custom 文件时自动剔除标签并返回强 ETag
	w1 := httptest.NewRecorder()
	r.ServeHTTP(w1, httptest.NewRequest(http.MethodGet, "/", nil))
	if w1.Code != http.StatusOK || !strings.Contains(w1.Body.String(), "OK") {
		t.Fatalf("expected 200 embedded index, got %d %s", w1.Code, w1.Body.String())
	}
	if strings.Contains(w1.Body.String(), "/custom/index.css") {
		t.Fatalf("expected missing custom css omitted in embedded mode")
	}
	etag := w1.Header().Get("ETag")
	if etag == "" {
		t.Fatalf("expected ETag on embedded index")
	}

	// 2. 放入外部 custom/index.css 后，内嵌模式依然动态加载该标签
	if err := os.WriteFile(filepath.Join(customDir, "index.css"), []byte("body{color:teal}"), 0644); err != nil {
		t.Fatalf("write custom css: %v", err)
	}
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, httptest.NewRequest(http.MethodGet, "/", nil))
	if !strings.Contains(w2.Body.String(), "/custom/index.css") || w2.Header().Get("ETag") == etag {
		t.Fatalf("expected embedded index to pick up external custom/index.css and update ETag")
	}

	// 3. 内嵌 /assets/* 正常带 immutable，缺失文件 404 不带 immutable
	w3 := httptest.NewRecorder()
	r.ServeHTTP(w3, httptest.NewRequest(http.MethodGet, "/assets/app.js", nil))
	if w3.Code != http.StatusOK || !strings.Contains(w3.Header().Get("Cache-Control"), "immutable") {
		t.Fatalf("expected 200 immutable for embedded asset, got %d %q", w3.Code, w3.Header().Get("Cache-Control"))
	}
	w4 := httptest.NewRecorder()
	r.ServeHTTP(w4, httptest.NewRequest(http.MethodGet, "/assets/missing.js", nil))
	if w4.Code != http.StatusNotFound || strings.Contains(w4.Header().Get("Cache-Control"), "immutable") {
		t.Fatalf("expected 404 without immutable for missing embedded asset, got %d %q", w4.Code, w4.Header().Get("Cache-Control"))
	}

	// 4. 内嵌 /sw.js 仍保持严格 no-store
	w5 := httptest.NewRecorder()
	r.ServeHTTP(w5, httptest.NewRequest(http.MethodGet, "/sw.js", nil))
	if w5.Code != http.StatusOK || !strings.Contains(w5.Header().Get("Cache-Control"), "no-store") {
		t.Fatalf("expected 200 no-store for embedded /sw.js, got %d %q", w5.Code, w5.Header().Get("Cache-Control"))
	}

	// 5. 内嵌 /extension-bridge.js 正常返回并带 no-cache（允许升级后即时更新）
	w6 := httptest.NewRecorder()
	r.ServeHTTP(w6, httptest.NewRequest(http.MethodGet, "/extension-bridge.js", nil))
	if w6.Code != http.StatusOK || !strings.Contains(w6.Body.String(), "__ANGE_PANEL_EXT_BRIDGE__") {
		t.Fatalf("expected 200 embedded /extension-bridge.js, got %d %q", w6.Code, w6.Body.String())
	}
	if !strings.Contains(w6.Header().Get("Cache-Control"), "no-cache") {
		t.Fatalf("expected no-cache for /extension-bridge.js, got %q", w6.Header().Get("Cache-Control"))
	}

	// 6. 内嵌 /ange-panel-extension.zip 正常下载并带附件头与 no-cache
	w7 := httptest.NewRecorder()
	r.ServeHTTP(w7, httptest.NewRequest(http.MethodGet, "/ange-panel-extension.zip", nil))
	if w7.Code != http.StatusOK || !strings.HasPrefix(w7.Body.String(), "PK") {
		t.Fatalf("expected 200 embedded /ange-panel-extension.zip, got %d %q", w7.Code, w7.Body.String())
	}
	if !strings.Contains(w7.Header().Get("Content-Disposition"), "ange-panel-extension.zip") {
		t.Fatalf("expected attachment header for /ange-panel-extension.zip, got %q", w7.Header().Get("Content-Disposition"))
	}
	if !strings.Contains(w7.Header().Get("Cache-Control"), "no-cache") {
		t.Fatalf("expected no-cache for /ange-panel-extension.zip, got %q", w7.Header().Get("Cache-Control"))
	}
}
