package panel

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sun-panel/api/api_v1/common/apiReturn"
	"sun-panel/api/api_v1/common/base"
	"sun-panel/global"
	"sun-panel/lib/siteFavicon"
	"sun-panel/models"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

const (
	iconifyAPIBase            = "https://api.iconify.design"
	iconifyDefaultLimit       = 48
	iconifyMaxLimit           = 96
	iconifySearchMaxBytes     = 2 * 1024 * 1024
	iconifyMaxSVGBytes        = 256 * 1024
	iconifyRequestTimeout     = 10 * time.Second
	iconifyPreviewRateMaxHits = 300
	iconifySVGHeight          = 96
)

var (
	iconifySegmentRe   = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)
	errIconifyNotFound = errors.New("iconify icon not found")
)

type IconifyIcon struct {
	once          sync.Once
	cache         *igoutuPreviewCache
	defaultClient *http.Client
	HTTPClient    *http.Client

	flightMu sync.Mutex
	inFlight map[string]*igoutuInFlightCall

	dlMu     sync.Mutex
	dlLocks  map[string]*sync.Mutex
	rateMu   sync.Mutex
	rateHits map[string]igoutuRateWindow
}

func (a *IconifyIcon) initOnce() {
	a.once.Do(func() {
		if a.cache == nil {
			a.cache = newIgoutuPreviewCache()
		}
		if a.inFlight == nil {
			a.inFlight = make(map[string]*igoutuInFlightCall)
		}
		if a.dlLocks == nil {
			a.dlLocks = make(map[string]*sync.Mutex)
		}
		if a.rateHits == nil {
			a.rateHits = make(map[string]igoutuRateWindow)
		}
		a.defaultClient = &http.Client{
			Timeout: iconifyRequestTimeout,
			Transport: &http.Transport{
				Proxy:                 http.ProxyFromEnvironment,
				TLSHandshakeTimeout:   6 * time.Second,
				ResponseHeaderTimeout: 8 * time.Second,
				IdleConnTimeout:       30 * time.Second,
				MaxIdleConns:          32,
				MaxIdleConnsPerHost:   16,
			},
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if len(via) >= 3 {
					return errors.New("too many redirects")
				}
				host := strings.ToLower(req.URL.Hostname())
				if host != "api.iconify.design" && !strings.HasSuffix(host, ".iconify.design") {
					return errors.New("blocked redirect host")
				}
				return nil
			},
		}
	})
}

func (a *IconifyIcon) httpClient() *http.Client {
	a.initOnce()
	if a.HTTPClient != nil {
		return a.HTTPClient
	}
	return a.defaultClient
}

func (a *IconifyIcon) allowPreviewHit(ip string, now time.Time) bool {
	a.initOnce()
	a.rateMu.Lock()
	defer a.rateMu.Unlock()
	if len(a.rateHits) > 2048 {
		for k, v := range a.rateHits {
			if now.After(v.resetAt) {
				delete(a.rateHits, k)
			}
		}
	}
	rec, ok := a.rateHits[ip]
	if !ok || now.After(rec.resetAt) {
		a.rateHits[ip] = igoutuRateWindow{count: 1, resetAt: now.Add(igoutuPreviewRateWindow)}
		return true
	}
	if rec.count >= iconifyPreviewRateMaxHits {
		return false
	}
	rec.count++
	a.rateHits[ip] = rec
	return true
}

func (a *IconifyIcon) lockDownloadKey(key string) func() {
	a.initOnce()
	a.dlMu.Lock()
	mu, ok := a.dlLocks[key]
	if !ok {
		if len(a.dlLocks) > 1024 {
			a.dlLocks = make(map[string]*sync.Mutex)
		}
		mu = &sync.Mutex{}
		a.dlLocks[key] = mu
	}
	a.dlMu.Unlock()
	mu.Lock()
	return mu.Unlock
}

func isValidIconifySegment(s string) bool {
	return iconifySegmentRe.MatchString(s)
}

func isIconifyMonoSVG(raw []byte) bool {
	return bytes.Contains(bytes.ToLower(raw), []byte("currentcolor"))
}

func iconifyLocalRelPath(userID uint, prefix, name string, mono bool) string {
	configUpload := strings.TrimRight(strings.TrimSpace(global.Config.GetValueString("base", "source_path")), "/")
	if configUpload == "" {
		configUpload = "./uploads"
	}
	tag := "iconify"
	if mono {
		tag = "iconify-mono"
	}
	return fmt.Sprintf("%s/iconify/u%d/%s--%s--%s.svg", configUpload, userID, tag, prefix, name)
}

func iconifySVGURL(prefix, name string) string {
	return fmt.Sprintf("%s/%s/%s.svg?height=%d", iconifyAPIBase, url.PathEscape(prefix), url.PathEscape(name), iconifySVGHeight)
}

func (a *IconifyIcon) fetchUpstreamBytes(ctx context.Context, rawURL, accept string, maxBytes int64) ([]byte, int, error) {
	client := a.httpClient()
	attempts := 2
	if a.HTTPClient != nil {
		attempts = 1
	}

	var lastErr error
	var lastStatus int
	for i := 0; i < attempts; i++ {
		reqCtx, cancel := context.WithTimeout(ctx, iconifyRequestTimeout)
		req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, rawURL, nil)
		if err != nil {
			cancel()
			return nil, 0, err
		}
		req.Header.Set("User-Agent", igoutuUserAgent)
		if accept != "" {
			req.Header.Set("Accept", accept)
		}
		resp, err := client.Do(req)
		if err != nil {
			cancel()
			lastErr = err
			continue
		}
		body, readErr := io.ReadAll(io.LimitReader(resp.Body, maxBytes+1))
		_ = resp.Body.Close()
		cancel()
		if readErr != nil {
			lastErr = readErr
			lastStatus = resp.StatusCode
			continue
		}
		if int64(len(body)) > maxBytes {
			return nil, resp.StatusCode, errors.New("upstream response too large")
		}
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			return body, resp.StatusCode, nil
		}
		lastStatus = resp.StatusCode
		lastErr = fmt.Errorf("upstream status %d", resp.StatusCode)
		if resp.StatusCode >= 400 && resp.StatusCode < 500 && resp.StatusCode != http.StatusTooManyRequests {
			return body, resp.StatusCode, lastErr
		}
	}

	if lastErr != nil {
		return nil, lastStatus, lastErr
	}
	return nil, lastStatus, fmt.Errorf("upstream status %d", lastStatus)
}

func (a *IconifyIcon) fetchSVG(ctx context.Context, prefix, name string) ([]byte, error) {
	a.initOnce()
	if !isValidIconifySegment(prefix) || !isValidIconifySegment(name) {
		return nil, errors.New("图标标识不合法")
	}
	cacheKey := prefix + ":" + name
	if cached, ok := a.cache.get(cacheKey, time.Now()); ok {
		return cached, nil
	}

	a.flightMu.Lock()
	if call, waiting := a.inFlight[cacheKey]; waiting {
		a.flightMu.Unlock()
		select {
		case <-call.done:
			if call.err != nil {
				return nil, call.err
			}
			cp := make([]byte, len(call.data))
			copy(cp, call.data)
			return cp, nil
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	call := &igoutuInFlightCall{done: make(chan struct{})}
	a.inFlight[cacheKey] = call
	a.flightMu.Unlock()

	body, status, err := a.fetchUpstreamBytes(ctx, iconifySVGURL(prefix, name), "image/svg+xml,*/*;q=0.8", iconifyMaxSVGBytes)
	if err != nil {
		if status == http.StatusNotFound {
			call.err = errIconifyNotFound
		} else {
			call.err = fmt.Errorf("拉取 Iconify 图标失败: %w", err)
		}
	} else if !siteFavicon.IsSafeSVGContent(body) {
		call.err = errors.New("Iconify 返回的 SVG 内容不合法或不安全")
	} else {
		call.data = body
		a.cache.set(cacheKey, body, time.Now())
	}

	close(call.done)
	a.flightMu.Lock()
	delete(a.inFlight, cacheKey)
	a.flightMu.Unlock()

	if call.err != nil {
		return nil, call.err
	}
	cp := make([]byte, len(call.data))
	copy(cp, call.data)
	return cp, nil
}

type iconifySearchUpstream struct {
	Icons       []string `json:"icons"`
	Total       int      `json:"total"`
	Collections map[string]struct {
		Name    string `json:"name"`
		Palette bool   `json:"palette"`
	} `json:"collections"`
}

// GET /api/panel/icon/iconify/search?q=...&limit=48
func (a *IconifyIcon) Search(c *gin.Context) {
	userInfo, _ := base.GetCurrentUserInfo(c)
	q := strings.TrimSpace(c.Query("q"))
	if q == "" {
		apiReturn.SuccessData(c, gin.H{
			"query": "",
			"total": 0,
			"items": []any{},
		})
		return
	}
	q = truncateRunes(q, 80)

	limit := iconifyDefaultLimit
	if rawLimit := strings.TrimSpace(c.Query("limit")); rawLimit != "" {
		if n, err := strconv.Atoi(rawLimit); err == nil && n > 0 {
			if n > iconifyMaxLimit {
				n = iconifyMaxLimit
			}
			limit = n
		}
	}

	params := url.Values{}
	params.Set("query", q)
	params.Set("limit", strconv.Itoa(limit))

	body, _, err := a.fetchUpstreamBytes(c.Request.Context(), iconifyAPIBase+"/search?"+params.Encode(), "application/json", iconifySearchMaxBytes)
	if err != nil {
		apiReturn.Error(c, "搜索 Iconify 图标失败，请稍后重试")
		return
	}

	var parsed iconifySearchUpstream
	if err := json.Unmarshal(body, &parsed); err != nil {
		apiReturn.Error(c, "解析 Iconify 搜索结果失败")
		return
	}

	existingByPath := make(map[string]string)
	if global.Db != nil {
		var files []models.File
		if err := global.Db.Select("src").Where("user_id = ? AND file_type = ? AND src LIKE ?", userInfo.ID, "icon", "%/iconify%").Find(&files).Error; err == nil {
			for _, f := range files {
				existingByPath[f.Src] = igoutuPublicURL(f.Src)
			}
		}
	}

	items := make([]gin.H, 0, len(parsed.Icons))
	seen := make(map[string]struct{}, len(parsed.Icons))
	for _, fullID := range parsed.Icons {
		parts := strings.SplitN(strings.TrimSpace(fullID), ":", 2)
		if len(parts) != 2 {
			continue
		}
		prefix := strings.ToLower(strings.TrimSpace(parts[0]))
		name := strings.ToLower(strings.TrimSpace(parts[1]))
		if !isValidIconifySegment(prefix) || !isValidIconifySegment(name) {
			continue
		}
		id := prefix + ":" + name
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}

		colInfo := parsed.Collections[prefix]
		colName := strings.TrimSpace(colInfo.Name)
		if colName == "" {
			colName = prefix
		}

		colorPath := iconifyLocalRelPath(userInfo.ID, prefix, name, false)
		monoPath := iconifyLocalRelPath(userInfo.ID, prefix, name, true)
		localSrc := ""
		downloaded := false
		if u, ok := existingByPath[colorPath]; ok {
			localSrc = u
			downloaded = true
		} else if u, ok := existingByPath[monoPath]; ok {
			localSrc = u
			downloaded = true
		}

		items = append(items, gin.H{
			"id":         id,
			"prefix":     prefix,
			"name":       name,
			"collection": colName,
			"palette":    colInfo.Palette,
			"previewUrl": fmt.Sprintf("/api/panel/icon/iconify/preview/%s/%s", url.PathEscape(prefix), url.PathEscape(name)),
			"downloaded": downloaded,
			"localSrc":   localSrc,
		})
	}

	apiReturn.SuccessData(c, gin.H{
		"query": q,
		"total": parsed.Total,
		"items": items,
	})
}

// GET /api/panel/icon/iconify/preview/:prefix/:name
func (a *IconifyIcon) Preview(c *gin.Context) {
	if !a.allowPreviewHit(c.ClientIP(), time.Now()) {
		c.String(http.StatusTooManyRequests, "rate limit exceeded")
		return
	}
	prefix := strings.ToLower(strings.TrimSpace(c.Param("prefix")))
	name := strings.ToLower(strings.TrimSpace(c.Param("name")))
	if !isValidIconifySegment(prefix) || !isValidIconifySegment(name) {
		c.String(http.StatusBadRequest, "invalid icon identifier")
		return
	}
	raw, err := a.fetchSVG(c.Request.Context(), prefix, name)
	if err != nil {
		if errors.Is(err, errIconifyNotFound) {
			c.String(http.StatusNotFound, "icon not found")
			return
		}
		c.String(http.StatusBadGateway, "preview unavailable")
		return
	}
	c.Header("Cache-Control", "private, max-age=3600")
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Content-Security-Policy", "sandbox")
	c.Data(http.StatusOK, "image/svg+xml; charset=utf-8", raw)
}

type iconifyDownloadReq struct {
	Prefix     string `json:"prefix"`
	Name       string `json:"name"`
	Collection string `json:"collection"`
}

// POST /api/panel/icon/iconify/download
func (a *IconifyIcon) Download(c *gin.Context) {
	userInfo, _ := base.GetCurrentUserInfo(c)
	req := iconifyDownloadReq{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}
	prefix := strings.ToLower(strings.TrimSpace(req.Prefix))
	name := strings.ToLower(strings.TrimSpace(req.Name))
	if !isValidIconifySegment(prefix) || !isValidIconifySegment(name) {
		apiReturn.ErrorParamFomat(c, "无效的 Iconify 图标标识")
		return
	}

	sourceID := prefix + ":" + name
	unlock := a.lockDownloadKey(fmt.Sprintf("%d:%s", userInfo.ID, sourceID))
	defer unlock()

	// 先查本地是否已有彩色或单色落盘版本，支持直接离线复用
	colorPath := iconifyLocalRelPath(userInfo.ID, prefix, name, false)
	monoPath := iconifyLocalRelPath(userInfo.ID, prefix, name, true)

	var existing models.File
	if global.Db != nil {
		if err := global.Db.Where("user_id = ? AND src IN ?", userInfo.ID, []string{colorPath, monoPath}).First(&existing).Error; err == nil {
			if _, statErr := os.Stat(existing.Src); statErr == nil {
				apiReturn.SuccessData(c, gin.H{
					"id":       existing.ID,
					"sourceId": sourceID,
					"src":      igoutuPublicURL(existing.Src),
					"fileName": existing.FileName,
					"reused":   true,
				})
				return
			}
		}

		if existing.ID == 0 {
			var iconCount int64
			if err := global.Db.Model(&models.File{}).Where("user_id = ? AND file_type = ?", userInfo.ID, "icon").Count(&iconCount).Error; err == nil && iconCount >= igoutuUserMaxIcons {
				apiReturn.Error(c, "本地图标数量已达上限，请清理未使用的图标后重试")
				return
			}
		}
	}

	rawSVG, err := a.fetchSVG(c.Request.Context(), prefix, name)
	if err != nil {
		apiReturn.Error(c, "下载 Iconify 图标失败，请稍后重试")
		return
	}

	mono := isIconifyMonoSVG(rawSVG)
	storedPath := iconifyLocalRelPath(userInfo.ID, prefix, name, mono)
	publicURL := igoutuPublicURL(storedPath)

	if err := writeFileAtomic(storedPath, rawSVG); err != nil {
		apiReturn.Error(c, "保存图标文件失败")
		return
	}

	displayName := truncateRunes(fmt.Sprintf("%s:%s", prefix, name), 80)

	var fileID uint
	if existing.ID != 0 {
		fileID = existing.ID
		if global.Db != nil {
			_ = global.Db.Model(&models.File{}).
				Where("id = ? AND user_id = ?", existing.ID, userInfo.ID).
				Updates(map[string]any{"src": storedPath, "file_name": displayName}).Error
		}
	} else if global.Db != nil {
		f := models.File{
			UserId:   userInfo.ID,
			FileName: displayName,
			Ext:      ".svg",
			Src:      storedPath,
			FileType: "icon",
		}
		if err := global.Db.Create(&f).Error; err != nil {
			_ = os.Remove(storedPath)
			apiReturn.ErrorDatabase(c, err.Error())
			return
		}
		fileID = f.ID
	}

	apiReturn.SuccessData(c, gin.H{
		"id":       fileID,
		"sourceId": sourceID,
		"src":      publicURL,
		"fileName": displayName,
		"reused":   false,
	})
}
