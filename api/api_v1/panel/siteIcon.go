package panel

import (
	"container/list"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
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
	siteIconMaxBytes          = 512 * 1024
	siteIconCacheCapacity     = 256
	siteIconCacheTTL          = 20 * time.Minute
	siteIconCandidateTimeout  = 4500 * time.Millisecond
	siteIconTotalTimeout      = 7 * time.Second
	siteIconPreviewRateMaxHit = 300
)

var (
	siteIconIDRe   = regexp.MustCompile(`^[0-9a-f]{16,32}$`)
	siteIconHostRe = regexp.MustCompile(`[^a-z0-9.-]+`)
)

func generateSitePreviewID() string {
	b := make([]byte, 12)
	if _, err := rand.Read(b); err == nil {
		return hex.EncodeToString(b)
	}
	sum := sha256.Sum256([]byte(fmt.Sprintf("%d", time.Now().UnixNano())))
	return hex.EncodeToString(sum[:12])
}

type siteIconCacheItem struct {
	key         string
	contentID   string
	ownerUserID uint
	data        []byte
	ext         string
	contentType string
	host        string
	label       string
	source      string
	expiresAt   time.Time
}

type siteIconMemoryCache struct {
	mu    sync.Mutex
	order *list.List
	items map[string]*list.Element
}

func newSiteIconMemoryCache() *siteIconMemoryCache {
	return &siteIconMemoryCache{
		order: list.New(),
		items: make(map[string]*list.Element),
	}
}

func (c *siteIconMemoryCache) get(key string, now time.Time) (*siteIconCacheItem, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	elem, ok := c.items[key]
	if !ok {
		return nil, false
	}
	entry := elem.Value.(*siteIconCacheItem)
	if now.After(entry.expiresAt) {
		c.order.Remove(elem)
		delete(c.items, key)
		return nil, false
	}
	c.order.MoveToFront(elem)
	cp := *entry
	cp.data = append([]byte(nil), entry.data...)
	return &cp, true
}

func (c *siteIconMemoryCache) set(entry *siteIconCacheItem, now time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	cp := *entry
	cp.data = append([]byte(nil), entry.data...)
	cp.expiresAt = now.Add(siteIconCacheTTL)

	if elem, ok := c.items[cp.key]; ok {
		elem.Value = &cp
		c.order.MoveToFront(elem)
		return
	}
	elem := c.order.PushFront(&cp)
	c.items[cp.key] = elem
	for c.order.Len() > siteIconCacheCapacity {
		oldest := c.order.Back()
		if oldest == nil {
			break
		}
		oldEntry := oldest.Value.(*siteIconCacheItem)
		c.order.Remove(oldest)
		delete(c.items, oldEntry.key)
	}
}

type SiteIcon struct {
	once       sync.Once
	cache      *siteIconMemoryCache
	HTTPClient *http.Client

	dlLockPool keyedLockPool[string]
	rateMu     sync.Mutex
	rateHits   map[string]igoutuRateWindow
}

func (a *SiteIcon) initOnce() {
	a.once.Do(func() {
		if a.cache == nil {
			a.cache = newSiteIconMemoryCache()
		}
		if a.rateHits == nil {
			a.rateHits = make(map[string]igoutuRateWindow)
		}
	})
}

func (a *SiteIcon) httpClient() *http.Client {
	a.initOnce()
	if a.HTTPClient != nil {
		return a.HTTPClient
	}
	return siteFavicon.SafeHTTPClient()
}

func (a *SiteIcon) allowPreviewHit(ip string, now time.Time) bool {
	a.initOnce()
	a.rateMu.Lock()
	defer a.rateMu.Unlock()
	pruneRateWindowMap(a.rateHits, now, 2048)
	rec, ok := a.rateHits[ip]
	if !ok || now.After(rec.resetAt) {
		a.rateHits[ip] = igoutuRateWindow{count: 1, resetAt: now.Add(igoutuPreviewRateWindow)}
		return true
	}
	if rec.count >= siteIconPreviewRateMaxHit {
		return false
	}
	rec.count++
	a.rateHits[ip] = rec
	return true
}

func (a *SiteIcon) lockDownloadKey(key string) func() {
	a.initOnce()
	return a.dlLockPool.Lock(key)
}

func normalizeSiteInputURL(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	lower := strings.ToLower(s)
	if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") {
		return s
	}
	if strings.Contains(s, "://") || strings.HasPrefix(s, "/") || strings.ContainsAny(s, " \t\r\n") {
		return s
	}
	return "https://" + s
}

func sanitizeSiteHostSlug(host string) string {
	h := strings.ToLower(strings.TrimSpace(host))
	h = strings.TrimPrefix(h, "www.")
	h = siteIconHostRe.ReplaceAllString(h, "-")
	h = strings.Trim(h, ".-")
	if h == "" {
		return "site"
	}
	if len(h) > 48 {
		h = h[:48]
	}
	return h
}

func siteIconContentType(ext string) string {
	switch strings.ToLower(ext) {
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".gif":
		return "image/gif"
	case ".webp":
		return "image/webp"
	case ".ico":
		return "image/x-icon"
	case ".svg":
		return "image/svg+xml; charset=utf-8"
	default:
		return "application/octet-stream"
	}
}

func siteIconLocalRelPath(userID uint, hostSlug, id, ext string) string {
	configUpload := strings.TrimRight(strings.TrimSpace(global.Config.GetValueString("base", "source_path")), "/")
	if configUpload == "" {
		configUpload = "./uploads"
	}
	return fmt.Sprintf("%s/site-icon/u%d/site--%s--%s%s", configUpload, userID, hostSlug, id, ext)
}

func (a *SiteIcon) fetchCandidateImage(ctx context.Context, rawURL string) ([]byte, string, error) {
	if _, err := siteFavicon.ValidateTargetURL(rawURL); err != nil {
		return nil, "", err
	}
	reqCtx, cancel := context.WithTimeout(ctx, siteIconCandidateTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, "", err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/122.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "image/avif,image/webp,image/png,image/svg+xml,image/*;q=0.8,*/*;q=0.5")

	resp, err := a.httpClient().Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, "", fmt.Errorf("status %d", resp.StatusCode)
	}
	if resp.ContentLength > siteIconMaxBytes {
		return nil, "", errors.New("image too large")
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, siteIconMaxBytes+1))
	if err != nil {
		return nil, "", err
	}
	if len(body) == 0 || int64(len(body)) > siteIconMaxBytes {
		return nil, "", errors.New("invalid image size")
	}

	ext, err := siteFavicon.DetectImageExt(body)
	if err != nil {
		return nil, "", err
	}
	return body, ext, nil
}

type siteCandidatesReq struct {
	Url string `json:"url"`
}

// POST /api/panel/icon/site/candidates
func (a *SiteIcon) Candidates(c *gin.Context) {
	a.initOnce()
	userInfo, _ := base.GetCurrentUserInfo(c)

	req := siteCandidatesReq{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}

	targetURL := normalizeSiteInputURL(req.Url)
	parsedURL, err := siteFavicon.ValidateTargetURL(targetURL)
	if err != nil {
		apiReturn.Error(c, "请输入有效的 http:// 或 https:// 网址")
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), siteIconTotalTimeout)
	defer cancel()

	rawTitle, candidates := siteFavicon.FetchPageIconsWithClient(ctx, a.httpClient(), targetURL)
	if tt := getToutiaoTitle(parsedURL); tt != "" {
		rawTitle = tt
	}
	pageTitle := ""
	if rawTitle != "" {
		cleaned := reWhitespace.ReplaceAllString(html.UnescapeString(strings.TrimSpace(rawTitle)), " ")
		pageTitle = truncateRunes(cleaned, 100)
	}

	host := parsedURL.Hostname()
	hostSlug := sanitizeSiteHostSlug(host)

	type fetchedCandidate struct {
		idx       int
		candidate siteFavicon.SiteIconCandidate
		data      []byte
		ext       string
		bodyHash  string
	}

	results := make([]*fetchedCandidate, len(candidates))
	var wg sync.WaitGroup
	sem := make(chan struct{}, 6)
	for i, cand := range candidates {
		wg.Add(1)
		go func(idx int, item siteFavicon.SiteIconCandidate) {
			defer wg.Done()
			select {
			case sem <- struct{}{}:
				defer func() { <-sem }()
			case <-ctx.Done():
				return
			}
			data, ext, fetchErr := a.fetchCandidateImage(ctx, item.URL)
			if fetchErr != nil || len(data) == 0 {
				return
			}
			sum := sha256.Sum256(data)
			results[idx] = &fetchedCandidate{
				idx:       idx,
				candidate: item,
				data:      data,
				ext:       ext,
				bodyHash:  hex.EncodeToString(sum[:]),
			}
		}(i, cand)
	}
	wg.Wait()

	existingByPath := make(map[string]string)
	if global.Db != nil {
		var files []models.File
		if err := global.Db.Select("src").Where("user_id = ? AND file_type = ? AND src LIKE ?", userInfo.ID, "icon", "%/site-icon/%").Find(&files).Error; err == nil {
			for _, f := range files {
				existingByPath[f.Src] = igoutuPublicURL(f.Src)
			}
		}
	}

	now := time.Now()
	seenBody := make(map[string]struct{})
	items := make([]gin.H, 0, len(results))
	for _, r := range results {
		if r == nil {
			continue
		}
		if _, dup := seenBody[r.bodyHash]; dup {
			continue
		}
		seenBody[r.bodyHash] = struct{}{}

		idSum := sha256.Sum256([]byte(hostSlug + "|" + r.bodyHash))
		contentID := hex.EncodeToString(idSum[:])[:16]
		previewID := generateSitePreviewID()
		ct := siteIconContentType(r.ext)

		a.cache.set(&siteIconCacheItem{
			key:         previewID,
			contentID:   contentID,
			ownerUserID: userInfo.ID,
			data:        r.data,
			ext:         r.ext,
			contentType: ct,
			host:        host,
			label:       r.candidate.Label,
			source:      r.candidate.Source,
		}, now)

		relPath := siteIconLocalRelPath(userInfo.ID, hostSlug, contentID, r.ext)
		localSrc := ""
		downloaded := false
		if u, ok := existingByPath[relPath]; ok {
			localSrc = u
			downloaded = true
		}

		items = append(items, gin.H{
			"id":         previewID,
			"host":       host,
			"label":      r.candidate.Label,
			"source":     r.candidate.Source,
			"ext":        strings.TrimPrefix(r.ext, "."),
			"sizeBytes":  len(r.data),
			"previewUrl": fmt.Sprintf("/api/panel/icon/site/preview/%s", url.PathEscape(previewID)),
			"downloaded": downloaded,
			"localSrc":   localSrc,
		})
	}

	apiReturn.SuccessData(c, gin.H{
		"url":       parsedURL.String(),
		"host":      host,
		"pageTitle": pageTitle,
		"items":     items,
	})
}

// GET /api/panel/icon/site/preview/:id
func (a *SiteIcon) Preview(c *gin.Context) {
	a.initOnce()
	if !a.allowPreviewHit(c.ClientIP(), time.Now()) {
		c.String(http.StatusTooManyRequests, "rate limit exceeded")
		return
	}
	id := strings.ToLower(strings.TrimSpace(c.Param("id")))
	if !siteIconIDRe.MatchString(id) {
		c.String(http.StatusBadRequest, "invalid icon id")
		return
	}
	entry, ok := a.cache.get(id, time.Now())
	if !ok {
		c.String(http.StatusNotFound, "preview expired")
		return
	}
	c.Header("Cache-Control", "private, max-age=1200")
	c.Header("X-Content-Type-Options", "nosniff")
	if strings.EqualFold(entry.ext, ".svg") {
		c.Header("Content-Security-Policy", previewSVGSandboxCSP)
	}
	c.Data(http.StatusOK, entry.contentType, entry.data)
}

type siteDownloadReq struct {
	ID string `json:"id"`
}

// POST /api/panel/icon/site/download
func (a *SiteIcon) Download(c *gin.Context) {
	a.initOnce()
	userInfo, _ := base.GetCurrentUserInfo(c)
	req := siteDownloadReq{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}
	id := strings.ToLower(strings.TrimSpace(req.ID))
	if !siteIconIDRe.MatchString(id) {
		apiReturn.ErrorParamFomat(c, "invalid site icon id")
		return
	}

	unlock := a.lockDownloadKey(fmt.Sprintf("%d:%s", userInfo.ID, id))
	defer unlock()

	entry, ok := a.cache.get(id, time.Now())
	if !ok || (entry.ownerUserID != 0 && entry.ownerUserID != userInfo.ID) {
		apiReturn.Error(c, "图标预览缓存已过期，请重新点击获取后再选择")
		return
	}

	hostSlug := sanitizeSiteHostSlug(entry.host)
	fileHash := entry.contentID
	if fileHash == "" {
		fileHash = id
	}
	relPath := siteIconLocalRelPath(userInfo.ID, hostSlug, fileHash, entry.ext)

	if global.Db != nil {
		var existing models.File
		if err := global.Db.Where("user_id = ? AND src = ?", userInfo.ID, relPath).First(&existing).Error; err == nil {
			if st, statErr := os.Stat(relPath); statErr == nil && st.Size() > 0 {
				apiReturn.SuccessData(c, gin.H{
					"src":    igoutuPublicURL(relPath),
					"reused": true,
				})
				return
			}
		}
	}

	if err := os.MkdirAll(filepath.Dir(relPath), 0755); err != nil {
		apiReturn.Error(c, "创建图标保存目录失败")
		return
	}

	tmpPath := relPath + ".tmp"
	if err := os.WriteFile(tmpPath, entry.data, 0644); err != nil {
		apiReturn.Error(c, "保存站点图标失败")
		return
	}
	if err := os.Rename(tmpPath, relPath); err != nil {
		_ = os.Remove(tmpPath)
		apiReturn.Error(c, "保存站点图标失败")
		return
	}

	displayName := strings.TrimSpace(entry.host)
	if displayName == "" {
		displayName = "site-icon"
	}
	displayName = truncateRunes(displayName, 80)

	if global.Db != nil {
		var existing models.File
		if err := global.Db.Where("user_id = ? AND src = ?", userInfo.ID, relPath).First(&existing).Error; err != nil {
			f := models.File{
				UserId:   userInfo.ID,
				FileName: displayName,
				Ext:      entry.ext,
				Src:      relPath,
				FileType: "icon",
			}
			if addErr := global.Db.Create(&f).Error; addErr != nil {
				_ = os.Remove(relPath)
				apiReturn.ErrorDatabase(c, addErr.Error())
				return
			}
		}
	}

	apiReturn.SuccessData(c, gin.H{
		"src":    igoutuPublicURL(relPath),
		"reused": false,
	})
}
