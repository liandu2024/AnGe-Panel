package router

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sun-panel/global"
	"sun-panel/router/openness"
	"sun-panel/router/panel"
	"sun-panel/router/system"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

const svgSandboxCSPHeader = "sandbox; default-src 'none'; style-src 'unsafe-inline'; frame-ancestors 'self'"

func normalizeUploadMountPath(sourcePath string) (cleanMountPath, cleanMountPrefix string) {
	trimmed := strings.TrimSpace(sourcePath)
	if trimmed == "" {
		trimmed = "./uploads"
	}
	cleaned := filepath.ToSlash(filepath.Clean(trimmed))
	cleaned = strings.TrimPrefix(cleaned, "./")
	for strings.HasPrefix(cleaned, "../") {
		cleaned = strings.TrimPrefix(cleaned, "../")
	}
	cleaned = strings.TrimLeft(cleaned, "/")
	if cleaned == "" || cleaned == "." {
		cleaned = "uploads"
	}
	cleanMountPath = "/" + cleaned
	cleanMountPrefix = strings.TrimRight(cleanMountPath, "/") + "/"
	return cleanMountPath, cleanMountPrefix
}

func configureTrustedProxies(r *gin.Engine) {
	raw := ""
	if global.Config != nil {
		raw = strings.TrimSpace(global.Config.GetValueString("base", "trusted_proxies"))
	}
	if raw == "" {
		// 默认不信任任意客户端 X-Forwarded-For / X-Real-IP，防止伪造 IP 绕过防爆破与限流
		_ = r.SetTrustedProxies(nil)
		return
	}
	parts := strings.Split(raw, ",")
	proxies := make([]string, 0, len(parts))
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			proxies = append(proxies, trimmed)
		}
	}
	if len(proxies) == 0 {
		_ = r.SetTrustedProxies(nil)
		return
	}
	if err := r.SetTrustedProxies(proxies); err != nil {
		if global.Logger != nil {
			global.Logger.Warnf("invalid trusted_proxies config %q: %v, fallback to nil", raw, err)
		}
		_ = r.SetTrustedProxies(nil)
	}
}

func resolveSafeSubPath(baseDir, relPath string) (string, bool) {
	cleanRel := strings.TrimPrefix(path.Clean("/"+relPath), "/")
	if cleanRel == "" || cleanRel == "." {
		return "", false
	}
	absBase, err := filepath.Abs(baseDir)
	if err != nil {
		return "", false
	}
	if realBase, err := filepath.EvalSymlinks(absBase); err == nil {
		absBase = realBase
	}
	fullPath := filepath.Join(absBase, filepath.FromSlash(cleanRel))
	absTarget, err := filepath.Abs(fullPath)
	if err != nil {
		return "", false
	}
	if realTarget, err := filepath.EvalSymlinks(absTarget); err == nil {
		absTarget = realTarget
	}
	rel, err := filepath.Rel(absBase, absTarget)
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", false
	}
	return absTarget, true
}

// 初始化总路由
func InitRouters(addr string) error {
	router := gin.Default()
	configureTrustedProxies(router)

	// 先计算上传目录挂载路径，供静态安全/缓存头中间件复用
	sourcePath := strings.TrimSpace(global.Config.GetValueString("base", "source_path"))
	if sourcePath == "" {
		sourcePath = "./uploads"
	}
	mountPath, mountPrefix := normalizeUploadMountPath(sourcePath)

	router.Use(staticCacheControl(mountPrefix))
	rootRouter := router.Group("/")
	routerGroup := rootRouter.Group("api")

	// 接口
	system.Init(routerGroup)
	panel.Init(routerGroup)
	openness.Init(routerGroup)

	// WEB文件服务
	{
		webPath := "./web"
		indexHandler := serveIndexHTML(webPath)
		router.GET("/", indexHandler)
		router.HEAD("/", indexHandler)
		router.GET("/index.html", indexHandler)
		router.HEAD("/index.html", indexHandler)
		router.StaticFile("/sw.js", webPath+"/sw.js")
		router.StaticFile("/service-worker.js", webPath+"/service-worker.js")
		router.Static("/assets", webPath+"/assets")
		router.GET("/custom/*filepath", func(c *gin.Context) {
			reqPath := c.Param("filepath")
			cleanRel := strings.TrimPrefix(path.Clean("/"+reqPath), "/")
			if cleanRel == "" || cleanRel == "." {
				c.Status(http.StatusNotFound)
				return
			}
			customRoot := filepath.Join(webPath, "custom")
			if safePath, ok := resolveSafeSubPath(customRoot, cleanRel); ok {
				if st, err := os.Stat(safePath); err == nil && !st.IsDir() {
					if strings.HasSuffix(strings.ToLower(safePath), ".svg") {
						c.Header("Content-Security-Policy", svgSandboxCSPHeader)
					}
					c.File(safePath)
					return
				}
			}
			switch cleanRel {
			case "index.css":
				c.Data(http.StatusOK, "text/css; charset=utf-8", []byte("/* custom stylesheet */\n"))
			case "index.js":
				c.Data(http.StatusOK, "application/javascript; charset=utf-8", []byte("// custom script\n"))
			default:
				c.Status(http.StatusNotFound)
			}
		})
		router.StaticFile("/favicon.ico", webPath+"/favicon.ico")
		router.StaticFile("/favicon.svg", webPath+"/favicon.svg")
	}

	// 上传的文件
	router.Static(mountPath, sourcePath)

	global.Logger.Info("AnGe-Panel is Started.  Listening and serving HTTP on ", addr)
	return router.Run(addr)
}

type statusAwareCacheWriter struct {
	gin.ResponseWriter
	wroteHeader   bool
	cacheControl  string
	nosniff       bool
	svgSandboxCSP bool
}

func (w *statusAwareCacheWriter) applyHeaders(code int) {
	if w.wroteHeader {
		return
	}
	w.wroteHeader = true
	if w.nosniff {
		w.Header().Set("X-Content-Type-Options", "nosniff")
	}
	if w.svgSandboxCSP {
		w.Header().Set("Content-Security-Policy", svgSandboxCSPHeader)
	}
	if w.cacheControl != "" && ((code >= http.StatusOK && code < http.StatusMultipleChoices) || code == http.StatusNotModified) {
		w.Header().Set("Cache-Control", w.cacheControl)
	}
}

func (w *statusAwareCacheWriter) WriteHeader(code int) {
	w.applyHeaders(code)
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusAwareCacheWriter) Write(data []byte) (int, error) {
	w.applyHeaders(http.StatusOK)
	return w.ResponseWriter.Write(data)
}

type cachedIndexSnapshot struct {
	indexMod time.Time
	indexSz  int64
	hasCSS   bool
	hasJS    bool
	body     []byte
	etag     string
}

// serveIndexHTML 提供入口文档；若用户未放置 custom/index.css 或 custom/index.js，则按需剔除对应标签以避免首屏无效阻塞请求，
// 并基于 mtime 缓存渲染字节与强 ETag 以支持 If-None-Match 304 协商缓存。
func serveIndexHTML(webPath string) gin.HandlerFunc {
	const (
		customCSSLink = `<link rel="stylesheet" href="/custom/index.css">`
		customJSTag   = `<script defer src="/custom/index.js"></script>`
	)
	var (
		mu   sync.RWMutex
		snap cachedIndexSnapshot
	)

	fileExists := func(p string) bool {
		st, err := os.Stat(p)
		return err == nil && !st.IsDir()
	}

	return func(c *gin.Context) {
		indexPath := filepath.Join(webPath, "index.html")
		idxStat, err := os.Stat(indexPath)
		if err != nil || idxStat.IsDir() {
			c.Status(http.StatusNotFound)
			return
		}
		hasCSS := fileExists(filepath.Join(webPath, "custom", "index.css"))
		hasJS := fileExists(filepath.Join(webPath, "custom", "index.js"))

		mu.RLock()
		cur := snap
		mu.RUnlock()

		if len(cur.body) == 0 || !cur.indexMod.Equal(idxStat.ModTime()) || cur.indexSz != idxStat.Size() || cur.hasCSS != hasCSS || cur.hasJS != hasJS {
			raw, readErr := os.ReadFile(indexPath)
			if readErr != nil {
				c.Status(http.StatusNotFound)
				return
			}
			html := string(raw)
			if !hasCSS {
				html = strings.ReplaceAll(html, customCSSLink, "")
			}
			if !hasJS {
				html = strings.ReplaceAll(html, customJSTag, "")
			}
			body := []byte(html)
			sum := sha256.Sum256(body)
			etag := `"` + hex.EncodeToString(sum[:12]) + `"`
			nextSnap := cachedIndexSnapshot{
				indexMod: idxStat.ModTime(),
				indexSz:  idxStat.Size(),
				hasCSS:   hasCSS,
				hasJS:    hasJS,
				body:     body,
				etag:     etag,
			}
			mu.Lock()
			snap = nextSnap
			mu.Unlock()
			cur = nextSnap
		}

		c.Header("ETag", cur.etag)
		c.Header("Content-Type", "text/html; charset=utf-8")
		if inm := strings.TrimSpace(c.GetHeader("If-None-Match")); inm != "" && (inm == cur.etag || inm == "W/"+cur.etag) {
			c.Status(http.StatusNotModified)
			return
		}
		if c.Request.Method == http.MethodHead {
			c.Status(http.StatusOK)
			return
		}
		c.Data(http.StatusOK, "text/html; charset=utf-8", cur.body)
	}
}

func staticCacheControl(uploadMountPrefix string) gin.HandlerFunc {
	if uploadMountPrefix == "" || uploadMountPrefix == "/" {
		uploadMountPrefix = "/uploads/"
	}
	return func(c *gin.Context) {
		p := c.Request.URL.Path

		// 全局基础安全响应头（防 MIME 嗅探、点击劫持、Referer 泄漏、跨源资源窃取与无关设备权限）
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("Referrer-Policy", "strict-origin-when-cross-origin")
		c.Header("Permissions-Policy", "camera=(), geolocation=(), microphone=()")
		c.Header("X-Frame-Options", "SAMEORIGIN")
		c.Header("Cross-Origin-Opener-Policy", "same-origin-allow-popups")
		c.Header("Cross-Origin-Resource-Policy", "same-origin")
		if !(strings.HasPrefix(p, uploadMountPrefix) && strings.HasSuffix(strings.ToLower(p), ".svg")) {
			c.Header("Content-Security-Policy", "frame-ancestors 'self'; object-src 'none'; base-uri 'self'")
		}

		switch {
		// Service Worker kill-switch 保持严格 no-store + 清缓存，确保旧版 PWA 彻底失效
		case p == "/sw.js" || p == "/service-worker.js":
			c.Header("Cache-Control", "no-store, no-cache, must-revalidate, max-age=0")
			c.Header("Pragma", "no-cache")
			c.Header("Expires", "0")
			c.Header("Clear-Site-Data", `"cache"`)
		// 入口文档与自定义脚本使用 no-cache + max-age=0：既保证升级后每次导航强制校验不读旧 UI，又不破坏浏览器 bfcache
		case p == "/" ||
			p == "/index.html" ||
			strings.HasPrefix(p, "/custom/"):
			c.Header("Cache-Control", "no-cache, must-revalidate, max-age=0")
		// Vite 构建产物带内容 Hash：仅对 2xx/304 响应启用长期不可变缓存
		case strings.HasPrefix(p, "/assets/"):
			c.Writer = &statusAwareCacheWriter{
				ResponseWriter: c.Writer,
				cacheControl:   "public, max-age=31536000, immutable",
				nosniff:        true,
			}
		// 用户上传图片与图标（跟随动态 source_path 挂载前缀）：仅对 2xx/304 缓存 + nosniff + SVG 严格 sandbox CSP
		case strings.HasPrefix(p, uploadMountPrefix):
			c.Writer = &statusAwareCacheWriter{
				ResponseWriter: c.Writer,
				cacheControl:   "public, max-age=86400",
				nosniff:        true,
				svgSandboxCSP:  strings.HasSuffix(strings.ToLower(p), ".svg"),
			}
		case p == "/favicon.ico" || p == "/favicon.svg":
			c.Writer = &statusAwareCacheWriter{
				ResponseWriter: c.Writer,
				cacheControl:   "public, max-age=3600",
				nosniff:        true,
			}
		}
		c.Next()
	}
}
