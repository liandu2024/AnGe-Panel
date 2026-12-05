package panel

import (
	"bytes"
	"container/list"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image/png"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sun-panel/api/api_v1/common/apiReturn"
	"sun-panel/api/api_v1/common/base"
	"sun-panel/global"
	"sun-panel/models"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

const (
	igoutuSearchEndpoint     = "https://search.icons8.com/api/iconsets/v5/search"
	igoutuImageEndpoint      = "https://img.icons8.com/"
	igoutuIconSize           = 96
	igoutuDefaultAmount      = 40
	igoutuMaxAmount          = 60
	igoutuSearchMaxBytes     = 1024 * 1024
	igoutuMaxPNGBytes        = 128 * 1024
	igoutuRequestTimeout     = 10 * time.Second
	igoutuPreviewCacheMax    = 160
	igoutuPreviewCacheTTL    = 15 * time.Minute
	igoutuPreviewRateWindow  = time.Minute
	igoutuPreviewRateMaxHits = 240
	igoutuUserMaxIcons       = 2000
	igoutuUserAgent          = "Mozilla/5.0 (compatible; AnGe-Panel/2.0)"
)

var (
	igoutuSourceIDRe = regexp.MustCompile(`^[A-Za-z0-9_-]{1,32}$`)
	igoutuPNGMagic   = []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}
	errIgoutuNotFound = errors.New("igoutu icon not found")
)

type igoutuPreviewEntry struct {
	key       string
	data      []byte
	expiresAt time.Time
}

// igoutuPreviewCache 真 LRU 缓存（container/list + map）
type igoutuPreviewCache struct {
	mu         sync.Mutex
	maxEntries int
	order      *list.List
	entries    map[string]*list.Element
}

func newIgoutuPreviewCache() *igoutuPreviewCache {
	return newPreviewCache(igoutuPreviewCacheMax)
}

func newPreviewCache(maxEntries int) *igoutuPreviewCache {
	if maxEntries <= 0 {
		maxEntries = igoutuPreviewCacheMax
	}
	return &igoutuPreviewCache{
		maxEntries: maxEntries,
		order:      list.New(),
		entries:    make(map[string]*list.Element),
	}
}

func (c *igoutuPreviewCache) get(id string, now time.Time) ([]byte, bool) {
	if c == nil {
		return nil, false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	elem, ok := c.entries[id]
	if !ok {
		return nil, false
	}
	ent := elem.Value.(*igoutuPreviewEntry)
	if now.After(ent.expiresAt) {
		c.order.Remove(elem)
		delete(c.entries, id)
		return nil, false
	}
	c.order.MoveToFront(elem)
	out := make([]byte, len(ent.data))
	copy(out, ent.data)
	return out, true
}

func (c *igoutuPreviewCache) set(id string, data []byte, now time.Time) {
	if c == nil || len(data) == 0 {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()

	cp := make([]byte, len(data))
	copy(cp, data)

	if elem, exists := c.entries[id]; exists {
		ent := elem.Value.(*igoutuPreviewEntry)
		ent.data = cp
		ent.expiresAt = now.Add(igoutuPreviewCacheTTL)
		c.order.MoveToFront(elem)
		return
	}

	maxEntries := c.maxEntries
	if maxEntries <= 0 {
		maxEntries = igoutuPreviewCacheMax
	}
	for len(c.entries) >= maxEntries {
		back := c.order.Back()
		if back == nil {
			break
		}
		old := back.Value.(*igoutuPreviewEntry)
		c.order.Remove(back)
		delete(c.entries, old.key)
	}

	elem := c.order.PushFront(&igoutuPreviewEntry{
		key:       id,
		data:      cp,
		expiresAt: now.Add(igoutuPreviewCacheTTL),
	})
	c.entries[id] = elem
}

type igoutuInFlightCall struct {
	done chan struct{}
	data []byte
	err  error
}

type igoutuRateWindow struct {
	count   int
	resetAt time.Time
}

type IgoutuIcon struct {
	once          sync.Once
	cache         *igoutuPreviewCache
	defaultClient *http.Client
	HTTPClient    *http.Client

	flightMu sync.Mutex
	inFlight map[string]*igoutuInFlightCall

	dlLockPool keyedLockPool[string]
	rateMu     sync.Mutex
	rateHits   map[string]igoutuRateWindow
}

func (a *IgoutuIcon) initOnce() {
	a.once.Do(func() {
		if a.cache == nil {
			a.cache = newIgoutuPreviewCache()
		}
		if a.inFlight == nil {
			a.inFlight = make(map[string]*igoutuInFlightCall)
		}
		if a.rateHits == nil {
			a.rateHits = make(map[string]igoutuRateWindow)
		}
		a.defaultClient = &http.Client{
			Timeout: igoutuRequestTimeout,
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
				if host != "icons8.com" && !strings.HasSuffix(host, ".icons8.com") &&
					host != "igoutu.cn" && !strings.HasSuffix(host, ".igoutu.cn") {
					return errors.New("blocked redirect host")
				}
				return nil
			},
		}
	})
}

func (a *IgoutuIcon) httpClient() *http.Client {
	a.initOnce()
	if a.HTTPClient != nil {
		return a.HTTPClient
	}
	return a.defaultClient
}

func (a *IgoutuIcon) allowPreviewHit(ip string, now time.Time) bool {
	a.initOnce()
	a.rateMu.Lock()
	defer a.rateMu.Unlock()
	pruneRateWindowMap(a.rateHits, now, 2048)
	rec, ok := a.rateHits[ip]
	if !ok || now.After(rec.resetAt) {
		a.rateHits[ip] = igoutuRateWindow{count: 1, resetAt: now.Add(igoutuPreviewRateWindow)}
		return true
	}
	if rec.count >= igoutuPreviewRateMaxHits {
		return false
	}
	rec.count++
	a.rateHits[ip] = rec
	return true
}

func (a *IgoutuIcon) lockDownloadKey(key string) func() {
	a.initOnce()
	return a.dlLockPool.Lock(key)
}

func isValidIgoutuSourceID(id string) bool {
	return igoutuSourceIDRe.MatchString(id)
}

func isValidPNGBytes(b []byte) bool {
	return len(b) >= len(igoutuPNGMagic) && len(b) <= igoutuMaxPNGBytes && bytes.HasPrefix(b, igoutuPNGMagic)
}

func igoutuPNGURL(sourceID string) string {
	return fmt.Sprintf("%s?size=%d&id=%s&format=png", igoutuImageEndpoint, igoutuIconSize, url.QueryEscape(sourceID))
}

func (a *IgoutuIcon) fetchUpstreamBytes(ctx context.Context, rawURL, accept string, maxBytes int64) ([]byte, int, error) {
	client := a.httpClient()
	attempts := 2
	if a.HTTPClient != nil {
		attempts = 1
	}

	var lastErr error
	var lastStatus int
	for i := 0; i < attempts; i++ {
		reqCtx, cancel := context.WithTimeout(ctx, igoutuRequestTimeout)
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

func (a *IgoutuIcon) fetchPNG(ctx context.Context, sourceID string) ([]byte, error) {
	a.initOnce()
	if !isValidIgoutuSourceID(sourceID) {
		return nil, errors.New("图标 ID 不合法")
	}
	if cached, ok := a.cache.get(sourceID, time.Now()); ok {
		return cached, nil
	}

	// 并发 singleflight 合并对同一 sourceID 的上游回源请求
	a.flightMu.Lock()
	if call, waiting := a.inFlight[sourceID]; waiting {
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
	a.inFlight[sourceID] = call
	a.flightMu.Unlock()

	// 使用独立超时上下文执行上游拉取，避免单个请求取消拖垮所有同 key 等待者，并通过 defer+recover 确保 inFlight 必清理
	func() {
		defer func() {
			if r := recover(); r != nil {
				call.err = fmt.Errorf("fetch igoutu panic: %v", r)
			}
			a.flightMu.Lock()
			delete(a.inFlight, sourceID)
			a.flightMu.Unlock()
			close(call.done)
		}()

		upstreamCtx, cancel := context.WithTimeout(context.Background(), igoutuRequestTimeout)
		defer cancel()

		body, status, err := a.fetchUpstreamBytes(upstreamCtx, igoutuPNGURL(sourceID), "image/png,image/*;q=0.8", igoutuMaxPNGBytes)
		if err != nil {
			if status == http.StatusNotFound {
				call.err = errIgoutuNotFound
			} else {
				call.err = fmt.Errorf("拉取 igoutu 图标失败: %w", err)
			}
		} else if !isValidPNGBytes(body) {
			call.err = errors.New("igoutu 返回的内容不是有效 PNG 图片")
		} else {
			call.data = body
			a.cache.set(sourceID, body, time.Now())
		}
	}()

	if call.err != nil {
		return nil, call.err
	}
	cp := make([]byte, len(call.data))
	copy(cp, call.data)
	return cp, nil
}

type igoutuSearchUpstream struct {
	Success    bool `json:"success"`
	Parameters struct {
		CountAll int `json:"countAll"`
	} `json:"parameters"`
	Icons []struct {
		ID          string `json:"id"`
		Name        string `json:"name"`
		CommonName  string `json:"commonName"`
		Category    string `json:"category"`
		Subcategory string `json:"subcategory"`
		Platform    string `json:"platform"`
		IsColor     bool   `json:"isColor"`
	} `json:"icons"`
}

func igoutuLocalRelPath(userID uint, sourceID string, mono bool) string {
	configUpload := strings.TrimRight(strings.TrimSpace(global.Config.GetValueString("base", "source_path")), "/")
	if configUpload == "" {
		configUpload = "./uploads"
	}
	if mono {
		return fmt.Sprintf("%s/igoutu/u%d/igoutu-mono-%s.png", configUpload, userID, sourceID)
	}
	return fmt.Sprintf("%s/igoutu/u%d/igoutu-%s.png", configUpload, userID, sourceID)
}

var igoutuDarkMonoPlatforms = map[string]struct{}{
	"ios7":                   {},
	"ios_filled":             {},
	"ios_glyphs":             {},
	"m_outlined":             {},
	"m_rounded":              {},
	"m_sharp":                {},
	"m_two_tone":             {},
	"material":               {},
	"material-outlined":      {},
	"material-rounded":       {},
	"material-sharp":         {},
	"material-two-tone":      {},
	"win10":                  {},
	"win8":                   {},
	"android":                {},
	"androidl":               {},
	"fluent-systems-regular": {},
	"fluent-systems-filled":  {},
	"plumpy":                 {},
	"glyph-neue":             {},
	"p1em":                   {},
	"small":                  {},
	"tiny-glyph":             {},
	"sf-regular":             {},
	"sf-regular-filled":      {},
	"sf-black":               {},
	"sf-black-filled":        {},
	"sf-ultralight":          {},
	"sf-ultralight-filled":   {},
}

func isIgoutuMonoPlatform(platform string, isColor bool) bool {
	if !isColor {
		return true
	}
	_, ok := igoutuDarkMonoPlatforms[strings.ToLower(strings.TrimSpace(platform))]
	return ok
}

// isMonochromeDarkPNG 检测 PNG 图标是否几乎全部为纯黑/深灰单色透明像素（如 ios7、m_two_tone、plumpy）
func isMonochromeDarkPNG(raw []byte) (isMono bool, decoded bool) {
	img, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		return false, false
	}
	bounds := img.Bounds()
	visibleCount := 0
	darkMonoCount := 0
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			r32, g32, b32, a32 := img.At(x, y).RGBA()
			a := a32 >> 8
			if a <= 24 {
				continue
			}
			// 还原非预乘 RGB（RGBA() 返回预乘 16-bit 值）
			r := (r32 * 255) / a32
			g := (g32 * 255) / a32
			b := (b32 * 255) / a32
			maxC := r
			if g > maxC {
				maxC = g
			}
			if b > maxC {
				maxC = b
			}
			minC := r
			if g < minC {
				minC = g
			}
			if b < minC {
				minC = b
			}
			visibleCount++
			if maxC <= 55 && (maxC-minC) <= 24 {
				darkMonoCount++
			}
		}
	}
	if visibleCount == 0 {
		return false, true
	}
	return darkMonoCount*100 >= visibleCount*96, true
}

func igoutuPublicURL(storedPath string) string {
	s := strings.TrimSpace(storedPath)
	if strings.HasPrefix(s, "./") {
		return s[1:]
	}
	if strings.HasPrefix(s, "/") {
		return s
	}
	return "/" + s
}

func writeFileAtomic(targetPath string, data []byte) error {
	dir := filepath.Dir(targetPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".igoutu-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return err
	}
	if err := tmp.Chmod(0644); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	if err := os.Rename(tmpName, targetPath); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	return nil
}

// GET /api/panel/icon/igoutu/search?q=...&amount=40&offset=0
func (a *IgoutuIcon) Search(c *gin.Context) {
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

	amount := igoutuDefaultAmount
	if rawAmount := strings.TrimSpace(c.Query("amount")); rawAmount != "" {
		if n, err := strconv.Atoi(rawAmount); err == nil && n > 0 {
			if n > igoutuMaxAmount {
				n = igoutuMaxAmount
			}
			amount = n
		}
	}
	offset := 0
	if rawOffset := strings.TrimSpace(c.Query("offset")); rawOffset != "" {
		if n, err := strconv.Atoi(rawOffset); err == nil && n >= 0 && n <= 2000 {
			offset = n
		}
	}

	params := url.Values{}
	params.Set("term", q)
	params.Set("amount", strconv.Itoa(amount))
	params.Set("offset", strconv.Itoa(offset))
	params.Set("language", "zh")

	body, _, err := a.fetchUpstreamBytes(c.Request.Context(), igoutuSearchEndpoint+"?"+params.Encode(), "application/json", igoutuSearchMaxBytes)
	if err != nil {
		apiReturn.Error(c, "搜索 igoutu 图标失败，请稍后重试")
		return
	}

	var parsed igoutuSearchUpstream
	if err := json.Unmarshal(body, &parsed); err != nil {
		apiReturn.Error(c, "解析 igoutu 搜索结果失败")
		return
	}

	existingByPath := make(map[string]string)
	if global.Db != nil {
		var files []models.File
		if err := global.Db.Select("src").Where("user_id = ? AND file_type = ? AND src LIKE ?", userInfo.ID, "icon", "%/igoutu-%").Find(&files).Error; err == nil {
			for _, f := range files {
				existingByPath[f.Src] = igoutuPublicURL(f.Src)
			}
		}
	}

	items := make([]gin.H, 0, len(parsed.Icons))
	seen := make(map[string]struct{}, len(parsed.Icons))
	for _, raw := range parsed.Icons {
		sourceID := strings.TrimSpace(raw.ID)
		if !isValidIgoutuSourceID(sourceID) {
			continue
		}
		if _, dup := seen[sourceID]; dup {
			continue
		}
		seen[sourceID] = struct{}{}

		name := strings.TrimSpace(raw.Name)
		commonName := strings.TrimSpace(raw.CommonName)
		if name == "" {
			name = commonName
		}
		if name == "" {
			name = sourceID
		}

		isMono := isIgoutuMonoPlatform(raw.Platform, raw.IsColor)
		monoPath := igoutuLocalRelPath(userInfo.ID, sourceID, true)
		colorPath := igoutuLocalRelPath(userInfo.ID, sourceID, false)
		localSrc, downloaded := existingByPath[monoPath]
		if !downloaded {
			localSrc, downloaded = existingByPath[colorPath]
		}

		items = append(items, gin.H{
			"id":         sourceID,
			"name":       name,
			"commonName": commonName,
			"category":   strings.TrimSpace(raw.Category),
			"platform":   strings.TrimSpace(raw.Platform),
			"isColor":    raw.IsColor,
			"isMono":     isMono,
			"previewUrl": "/api/panel/icon/igoutu/preview/" + url.PathEscape(sourceID),
			"downloaded": downloaded,
			"localSrc":   localSrc,
		})
	}

	apiReturn.SuccessData(c, gin.H{
		"query": q,
		"total": parsed.Parameters.CountAll,
		"items": items,
	})
}

// GET /api/panel/icon/igoutu/preview/:id
func (a *IgoutuIcon) Preview(c *gin.Context) {
	if !a.allowPreviewHit(c.ClientIP(), time.Now()) {
		c.String(http.StatusTooManyRequests, "rate limit exceeded")
		return
	}
	sourceID := strings.TrimSpace(c.Param("id"))
	if !isValidIgoutuSourceID(sourceID) {
		c.String(http.StatusBadRequest, "invalid icon id")
		return
	}
	raw, err := a.fetchPNG(c.Request.Context(), sourceID)
	if err != nil {
		if errors.Is(err, errIgoutuNotFound) {
			c.String(http.StatusNotFound, "icon not found")
			return
		}
		c.String(http.StatusBadGateway, "preview unavailable")
		return
	}
	c.Header("Cache-Control", "private, max-age=3600")
	c.Header("X-Content-Type-Options", "nosniff")
	c.Data(http.StatusOK, "image/png", raw)
}

type igoutuDownloadReq struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	CommonName string `json:"commonName"`
	Platform   string `json:"platform"`
	Category   string `json:"category"`
}

// POST /api/panel/icon/igoutu/download
func (a *IgoutuIcon) Download(c *gin.Context) {
	userInfo, _ := base.GetCurrentUserInfo(c)
	req := igoutuDownloadReq{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}
	sourceID := strings.TrimSpace(req.ID)
	if !isValidIgoutuSourceID(sourceID) {
		apiReturn.ErrorParamFomat(c, "无效的 igoutu 图标 ID")
		return
	}

	// 按 (userID, sourceID) 串行化，防止并发写同一文件损坏及重复入库
	unlock := a.lockDownloadKey(fmt.Sprintf("%d:%s", userInfo.ID, sourceID))
	defer unlock()

	monoPath := igoutuLocalRelPath(userInfo.ID, sourceID, true)
	colorPath := igoutuLocalRelPath(userInfo.ID, sourceID, false)

	var existing models.File
	if global.Db != nil {
		if err := global.Db.Where("user_id = ? AND src IN ?", userInfo.ID, []string{monoPath, colorPath}).First(&existing).Error; err == nil {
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

	rawPNG, err := a.fetchPNG(c.Request.Context(), sourceID)
	if err != nil {
		apiReturn.Error(c, "下载 igoutu 图标失败，请稍后重试")
		return
	}

	isMono, decoded := isMonochromeDarkPNG(rawPNG)
	if !decoded {
		_, isMono = igoutuDarkMonoPlatforms[strings.ToLower(strings.TrimSpace(req.Platform))]
	}
	storedPath := igoutuLocalRelPath(userInfo.ID, sourceID, isMono)
	publicURL := igoutuPublicURL(storedPath)

	if err := writeFileAtomic(storedPath, rawPNG); err != nil {
		apiReturn.Error(c, "保存图标文件失败")
		return
	}

	displayName := strings.TrimSpace(req.Name)
	if displayName == "" {
		displayName = strings.TrimSpace(req.CommonName)
	}
	if displayName == "" {
		displayName = "igoutu-" + sourceID
	}
	displayName = truncateRunes(displayName, 80)

	var fileID uint
	if existing.ID != 0 {
		fileID = existing.ID
		if global.Db != nil {
			updates := map[string]any{}
			if existing.FileName != displayName {
				updates["file_name"] = displayName
			}
			if existing.Src != storedPath {
				updates["src"] = storedPath
			}
			if len(updates) > 0 {
				if err := global.Db.Model(&models.File{}).Where("id = ? AND user_id = ?", existing.ID, userInfo.ID).Updates(updates).Error; err != nil {
					apiReturn.ErrorDatabase(c, err.Error())
					return
				}
			}
		}
	} else if global.Db != nil {
		f := models.File{
			UserId:   userInfo.ID,
			FileName: displayName,
			Ext:      ".png",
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
