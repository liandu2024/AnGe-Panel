package router

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"mime"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path"
	"path/filepath"
	"strings"
	"sun-panel/global"
	"sun-panel/initialize/database"
	"sun-panel/router/openness"
	"sun-panel/router/panel"
	"sun-panel/router/system"
	"sync"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
)

const svgSandboxCSPHeader = "sandbox; default-src 'none'; style-src 'unsafe-inline'; frame-ancestors 'self'"

type webAssetSource struct {
	diskDir    string
	embedFS    fs.FS
	customDirs []string
}

func resolveWebAssetSource() webAssetSource {
	hasIndex := func(dir string) bool {
		if strings.TrimSpace(dir) == "" {
			return false
		}
		st, err := os.Stat(filepath.Join(dir, "index.html"))
		return err == nil && !st.IsDir()
	}

	if hasIndex(global.WebDir) {
		return webAssetSource{
			diskDir:    global.WebDir,
			embedFS:    global.EmbeddedWebFS,
			customDirs: []string{filepath.Join(global.WebDir, "custom"), "./custom"},
		}
	}
	if hasIndex("./web") {
		return webAssetSource{
			diskDir:    "./web",
			embedFS:    global.EmbeddedWebFS,
			customDirs: []string{filepath.Join("./web", "custom"), "./custom"},
		}
	}
	if global.EmbeddedWebFS != nil {
		return webAssetSource{
			embedFS:    global.EmbeddedWebFS,
			customDirs: []string{filepath.Join("./web", "custom"), "./custom"},
		}
	}
	return webAssetSource{
		diskDir:    "./web",
		customDirs: []string{filepath.Join("./web", "custom"), "./custom"},
	}
}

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

func serveSingleWebFile(src webAssetSource, relPath string) gin.HandlerFunc {
	cleanRel := strings.TrimPrefix(path.Clean("/"+relPath), "/")
	return func(c *gin.Context) {
		if src.diskDir != "" {
			if safePath, ok := resolveSafeSubPath(src.diskDir, cleanRel); ok {
				if st, err := os.Stat(safePath); err == nil && !st.IsDir() {
					c.File(safePath)
					return
				}
			}
		}
		if src.embedFS != nil {
			data, err := fs.ReadFile(src.embedFS, cleanRel)
			if err == nil {
				if ct := mime.TypeByExtension(path.Ext(cleanRel)); ct != "" {
					c.Header("Content-Type", ct)
				}
				http.ServeContent(c.Writer, c.Request, path.Base(cleanRel), time.Time{}, bytes.NewReader(data))
				return
			}
		}
		c.Status(http.StatusNotFound)
	}
}

func mountWebSubDir(r *gin.Engine, routePrefix string, src webAssetSource, subDir string) {
	if src.diskDir != "" {
		diskSub := filepath.Join(src.diskDir, subDir)
		if st, err := os.Stat(diskSub); err == nil && st.IsDir() {
			r.Static(routePrefix, diskSub)
			return
		}
	}
	if src.embedFS != nil {
		if sub, err := fs.Sub(src.embedFS, subDir); err == nil {
			r.StaticFS(routePrefix, http.FS(sub))
			return
		}
	}
	if src.diskDir != "" {
		r.Static(routePrefix, filepath.Join(src.diskDir, subDir))
	}
}

// BuildEngine 构建并返回配置完成的 Gin 引擎（支持磁盘与内嵌双源静态资源）。
func BuildEngine() (*gin.Engine, webAssetSource) {
	router := gin.Default()
	configureTrustedProxies(router)

	// 先计算上传目录挂载路径，供静态安全/缓存头中间件复用
	sourcePath := ""
	if global.Config != nil {
		sourcePath = strings.TrimSpace(global.Config.GetValueString("base", "source_path"))
	}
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

	// WEB 文件服务（优先外部 web 目录，不存在时无缝回退内置 dist/ 资源）
	webSrc := resolveWebAssetSource()
	{
		indexHandler := serveIndexHTMLFromSource(webSrc)
		router.GET("/", indexHandler)
		router.HEAD("/", indexHandler)
		router.GET("/index.html", indexHandler)
		router.HEAD("/index.html", indexHandler)

		for _, singleFile := range []string{
			"sw.js",
			"service-worker.js",
			"extension-bridge.js",
			"ange-panel-extension.zip",
			"favicon.ico",
			"favicon.svg",
			"favicon-black.svg",
			"logo.png",
		} {
			h := serveSingleWebFile(webSrc, singleFile)
			router.GET("/"+singleFile, h)
			router.HEAD("/"+singleFile, h)
		}

		mountWebSubDir(router, "/assets", webSrc, "assets")
		mountWebSubDir(router, "/static", webSrc, "static")

		router.GET("/custom/*filepath", func(c *gin.Context) {
			reqPath := c.Param("filepath")
			cleanRel := strings.TrimPrefix(path.Clean("/"+reqPath), "/")
			if cleanRel == "" || cleanRel == "." {
				c.Status(http.StatusNotFound)
				return
			}
			for _, customRoot := range webSrc.customDirs {
				if safePath, ok := resolveSafeSubPath(customRoot, cleanRel); ok {
					if st, err := os.Stat(safePath); err == nil && !st.IsDir() {
						if strings.HasSuffix(strings.ToLower(safePath), ".svg") {
							c.Header("Content-Security-Policy", svgSandboxCSPHeader)
						}
						c.File(safePath)
						return
					}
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
	}

	// 上传的文件
	router.Static(mountPath, sourcePath)
	return router, webSrc
}

// 初始化总路由并启动带优雅退出（SIGINT/SIGTERM -> HTTP Shutdown -> SQLite WAL Checkpoint）的 HTTP 服务
func InitRouters(addr string) error {
	engine, webSrc := BuildEngine()

	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("failed to listen on %s (check if the port is already in use or requires elevated privileges): %w", addr, err)
	}

	srv := &http.Server{
		Handler:           engine,
		ReadHeaderTimeout: 15 * time.Second,
	}

	webMode := "embedded"
	if webSrc.diskDir != "" {
		webMode = "disk:" + webSrc.diskDir
	}
	if global.Logger != nil {
		global.Logger.Infof("AnGe-Panel is started. Listening on %s (dataDir=%s, web=%s)", addr, global.DataDir, webMode)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	serveErrCh := make(chan error, 1)
	go func() {
		if serveErr := srv.Serve(ln); serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
			serveErrCh <- serveErr
			return
		}
		serveErrCh <- nil
	}()

	select {
	case serveErr := <-serveErrCh:
		_ = database.CloseDatabase(global.Db)
		return serveErr
	case newExe := <-global.SelfRestartCh:
		if global.Logger != nil {
			global.Logger.Infof("Self-update restart requested, draining HTTP connections and re-execing %s...", newExe)
		}
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if shutdownErr := srv.Shutdown(shutdownCtx); shutdownErr != nil && global.Logger != nil {
			global.Logger.Warnf("HTTP graceful shutdown warning before restart: %v", shutdownErr)
		}
		if dbErr := database.CloseDatabase(global.Db); dbErr != nil && global.Logger != nil {
			global.Logger.Warnf("Database close warning before restart: %v", dbErr)
		}
		if global.Logger != nil {
			_ = global.Logger.Sync()
		}
		if execErr := execSelfBinary(newExe); execErr != nil {
			if global.Logger != nil {
				global.Logger.Errorf("In-place exec restart failed (%v); exiting with code 1 for service manager respawn", execErr)
				_ = global.Logger.Sync()
			}
			os.Exit(1)
		}
		return nil
	case <-ctx.Done():
		if global.Logger != nil {
			global.Logger.Info("Shutdown signal received, draining HTTP connections and checkpointing database...")
		}
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if shutdownErr := srv.Shutdown(shutdownCtx); shutdownErr != nil && global.Logger != nil {
			global.Logger.Warnf("HTTP graceful shutdown warning: %v", shutdownErr)
		}
		if dbErr := database.CloseDatabase(global.Db); dbErr != nil && global.Logger != nil {
			global.Logger.Warnf("Database close warning: %v", dbErr)
		}
		if global.Logger != nil {
			_ = global.Logger.Sync()
		}
		return nil
	}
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
	fromEmbed bool
	indexMod  time.Time
	indexSz   int64
	hasCSS    bool
	hasJS     bool
	body      []byte
	etag      string
}

// serveIndexHTML 保持向后兼容（供历史测试及外部磁盘目录模式调用）。
func serveIndexHTML(webPath string) gin.HandlerFunc {
	return serveIndexHTMLFromSource(webAssetSource{
		diskDir:    webPath,
		customDirs: []string{filepath.Join(webPath, "custom")},
	})
}

// serveIndexHTMLFromSource 提供入口文档，支持磁盘目录与内嵌 embed.FS 双源；
// 若用户未放置 custom/index.css 或 custom/index.js，则按需剔除对应标签以避免首屏无效阻塞请求，
// 并基于内容生成强 ETag 支持 If-None-Match 304 协商缓存。
func serveIndexHTMLFromSource(src webAssetSource) gin.HandlerFunc {
	const (
		customCSSLink = `<link rel="stylesheet" href="/custom/index.css">`
		customJSTag   = `<script defer src="/custom/index.js"></script>`
	)
	var (
		mu   sync.RWMutex
		snap cachedIndexSnapshot
	)

	customFileExists := func(name string) bool {
		for _, dir := range src.customDirs {
			if st, err := os.Stat(filepath.Join(dir, name)); err == nil && !st.IsDir() {
				return true
			}
		}
		return false
	}

	return func(c *gin.Context) {
		hasCSS := customFileExists("index.css")
		hasJS := customFileExists("index.js")

		var (
			fromEmbed bool
			idxMod    time.Time
			idxSz     int64
			indexPath string
		)
		if src.diskDir != "" {
			indexPath = filepath.Join(src.diskDir, "index.html")
			if idxStat, err := os.Stat(indexPath); err == nil && !idxStat.IsDir() {
				idxMod = idxStat.ModTime()
				idxSz = idxStat.Size()
			} else if src.embedFS != nil {
				fromEmbed = true
			} else {
				c.Status(http.StatusNotFound)
				return
			}
		} else if src.embedFS != nil {
			fromEmbed = true
		} else {
			c.Status(http.StatusNotFound)
			return
		}

		mu.RLock()
		cur := snap
		mu.RUnlock()

		needRebuild := len(cur.body) == 0 || cur.fromEmbed != fromEmbed || cur.hasCSS != hasCSS || cur.hasJS != hasJS
		if !fromEmbed {
			needRebuild = needRebuild || !cur.indexMod.Equal(idxMod) || cur.indexSz != idxSz
		}

		if needRebuild {
			var (
				raw     []byte
				readErr error
			)
			if fromEmbed {
				raw, readErr = fs.ReadFile(src.embedFS, "index.html")
			} else {
				raw, readErr = os.ReadFile(indexPath)
			}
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
				fromEmbed: fromEmbed,
				indexMod:  idxMod,
				indexSz:   idxSz,
				hasCSS:    hasCSS,
				hasJS:     hasJS,
				body:      body,
				etag:      etag,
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
		// 浏览器插件离线安装包：每次下载强制校验最新版本并附带下载文件名
		case p == "/ange-panel-extension.zip":
			c.Header("Cache-Control", "no-cache, must-revalidate, max-age=0")
			c.Header("Content-Disposition", `attachment; filename="ange-panel-extension.zip"`)
		// 入口文档、扩展桥接脚本与自定义脚本使用 no-cache + max-age=0：既保证升级后每次导航强制校验不读旧 UI，又不破坏浏览器 bfcache
		case p == "/" ||
			p == "/index.html" ||
			p == "/extension-bridge.js" ||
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
		case p == "/favicon.ico" || p == "/favicon.svg" || p == "/favicon-black.svg" || p == "/logo.png":
			c.Writer = &statusAwareCacheWriter{
				ResponseWriter: c.Writer,
				cacheControl:   "public, max-age=3600",
				nosniff:        true,
			}
		}
		c.Next()
	}
}
