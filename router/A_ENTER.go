package router

import (
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sun-panel/global"
	"sun-panel/router/openness"
	"sun-panel/router/panel"
	"sun-panel/router/system"

	"github.com/gin-gonic/gin"
)

// 初始化总路由
func InitRouters(addr string) error {
	router := gin.Default()

	// 先计算上传目录挂载路径，供静态安全/缓存头中间件复用
	sourcePath := strings.TrimSpace(global.Config.GetValueString("base", "source_path"))
	if sourcePath == "" {
		sourcePath = "./uploads"
	}
	mountPath := strings.TrimPrefix(sourcePath, ".")
	if !strings.HasPrefix(mountPath, "/") {
		mountPath = "/" + mountPath
	}
	mountPrefix := strings.TrimRight(mountPath, "/") + "/"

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
		router.StaticFile("/", webPath+"/index.html")
		router.StaticFile("/index.html", webPath+"/index.html")
		router.StaticFile("/sw.js", webPath+"/sw.js")
		router.StaticFile("/service-worker.js", webPath+"/service-worker.js")
		router.Static("/assets", webPath+"/assets")
		router.GET("/custom/*filepath", func(c *gin.Context) {
			reqPath := c.Param("filepath")
			cleanRel := strings.TrimPrefix(path.Clean("/"+reqPath), "/")
			if cleanRel == "" || cleanRel == "." || strings.Contains(cleanRel, "..") {
				c.Status(http.StatusNotFound)
				return
			}
			fullPath := filepath.Join(webPath, "custom", cleanRel)
			if st, err := os.Stat(fullPath); err == nil && !st.IsDir() {
				c.File(fullPath)
				return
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
		w.Header().Set("Content-Security-Policy", "sandbox; default-src 'none'; style-src 'unsafe-inline'; frame-ancestors 'self'")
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

func staticCacheControl(uploadMountPrefix string) gin.HandlerFunc {
	if uploadMountPrefix == "" || uploadMountPrefix == "/" {
		uploadMountPrefix = "/uploads/"
	}
	return func(c *gin.Context) {
		p := c.Request.URL.Path

		// 全局基础安全响应头（防 MIME 嗅探、点击劫持、Referer 泄漏与无关设备权限）
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("Referrer-Policy", "strict-origin-when-cross-origin")
		c.Header("Permissions-Policy", "camera=(), geolocation=(), microphone=()")
		c.Header("X-Frame-Options", "SAMEORIGIN")
		c.Header("Cross-Origin-Opener-Policy", "same-origin-allow-popups")
		if !(strings.HasPrefix(p, uploadMountPrefix) && strings.HasSuffix(strings.ToLower(p), ".svg")) {
			c.Header("Content-Security-Policy", "frame-ancestors 'self'")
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
