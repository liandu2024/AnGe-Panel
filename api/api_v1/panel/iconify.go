package panel

import (
	"bytes"
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"math"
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
	"sync/atomic"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

const (
	iconifyAPIBase                  = "https://api.iconify.design"
	iconifyDefaultLimit             = 48
	iconifyMaxLimit                 = 96
	iconifySearchMaxBytes           = 2 * 1024 * 1024
	iconifyBatchMaxBytes            = 4 * 1024 * 1024
	iconifyMaxSVGBytes              = 256 * 1024
	iconifyRequestTimeout           = 10 * time.Second
	iconifyPrefetchTimeout          = 8 * time.Second
	iconifySearchPrefetchWait       = 1200 * time.Millisecond
	iconifyMaxRetryAfterWait        = 2 * time.Second
	iconifyRateLimitMinCooldown     = 5 * time.Second
	iconifyRateLimitDefaultCooldown = 8 * time.Second
	iconifyRateLimitMaxCooldown     = 15 * time.Second
	iconifyPreviewRateMaxHits       = 300
	iconifyPreviewCacheMax          = 512
	iconifyMaxUpstreamConcurrency   = 6
	iconifyPrefetchWorkers          = 4
	iconifyBatchMaxIcons            = 24
	iconifyBatchMaxQueryLen         = 1400
	iconifyAliasMaxDepth            = 8
	iconifyMaxCoord                 = 1e6
	iconifySVGHeight                = 96
)

var (
	iconifySegmentRe          = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)
	errIconifyNotFound        = errors.New("iconify icon not found")
	errIconifyRateLimited     = errors.New("iconify upstream rate limited")
	errIconifyJSONUnavailable = errors.New("iconify json endpoint unavailable")
	errIconifyUnsafeSVG       = errors.New("Iconify 返回的 SVG 内容不合法或不安全")
)

type IconifyIcon struct {
	once             sync.Once
	cache            *igoutuPreviewCache
	defaultTransport *http.Transport
	defaultClient    *http.Client
	HTTPClient       *http.Client
	upstreamSem      chan struct{}
	maxAttempts      int
	rateLimitedUntil atomic.Int64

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
			a.cache = newPreviewCache(iconifyPreviewCacheMax)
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
		if a.upstreamSem == nil {
			a.upstreamSem = make(chan struct{}, iconifyMaxUpstreamConcurrency)
		}
		a.defaultTransport = &http.Transport{
			Proxy:                 http.ProxyFromEnvironment,
			TLSHandshakeTimeout:   6 * time.Second,
			ResponseHeaderTimeout: 8 * time.Second,
			IdleConnTimeout:       30 * time.Second,
			MaxIdleConns:          32,
			MaxIdleConnsPerHost:   16,
		}
		a.defaultClient = &http.Client{
			Timeout:   iconifyRequestTimeout,
			Transport: a.defaultTransport,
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

func (a *IconifyIcon) resetIdleConnections() {
	if a.HTTPClient == nil && a.defaultTransport != nil {
		a.defaultTransport.CloseIdleConnections()
	}
}

func (a *IconifyIcon) rateLimitRemaining(now time.Time) time.Duration {
	untilNano := a.rateLimitedUntil.Load()
	if untilNano == 0 {
		return 0
	}
	rem := time.Unix(0, untilNano).Sub(now)
	if rem <= 0 {
		return 0
	}
	return rem
}

func (a *IconifyIcon) isRateLimited() bool {
	return a.rateLimitRemaining(time.Now()) > 0
}

func (a *IconifyIcon) markRateLimited(retryAfter time.Duration) {
	cooldown := retryAfter
	if cooldown <= 0 {
		cooldown = iconifyRateLimitDefaultCooldown
	}
	if cooldown < iconifyRateLimitMinCooldown {
		cooldown = iconifyRateLimitMinCooldown
	}
	if cooldown > iconifyRateLimitMaxCooldown {
		cooldown = iconifyRateLimitMaxCooldown
	}
	target := time.Now().Add(cooldown).UnixNano()
	for {
		cur := a.rateLimitedUntil.Load()
		if cur >= target {
			return
		}
		if a.rateLimitedUntil.CompareAndSwap(cur, target) {
			return
		}
	}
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

func iconifyJSONURL(prefix string, names []string) string {
	params := url.Values{}
	params.Set("icons", strings.Join(names, ","))
	return fmt.Sprintf("%s/%s.json?%s", iconifyAPIBase, url.PathEscape(prefix), params.Encode())
}

func parseRetryAfterSeconds(raw string) (time.Duration, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, false
	}
	secs, err := strconv.Atoi(raw)
	if err != nil || secs <= 0 {
		return 0, false
	}
	return time.Duration(secs) * time.Second, true
}

func (a *IconifyIcon) acquireUpstreamSlot(ctx context.Context) (func(), error) {
	a.initOnce()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case a.upstreamSem <- struct{}{}:
		return func() { <-a.upstreamSem }, nil
	}
}

func sleepWithContext(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return ctx.Err()
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (a *IconifyIcon) upstreamAttempts() int {
	if a.maxAttempts > 0 {
		return a.maxAttempts
	}
	if a.HTTPClient != nil {
		return 1
	}
	return 2
}

func (a *IconifyIcon) doUpstreamRequest(ctx context.Context, client *http.Client, rawURL, accept string, maxBytes int64) ([]byte, int, http.Header, error) {
	release, semErr := a.acquireUpstreamSlot(ctx)
	if semErr != nil {
		return nil, 0, nil, semErr
	}
	defer release()

	reqCtx, cancel := context.WithTimeout(ctx, iconifyRequestTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, 0, nil, err
	}
	req.Header.Set("User-Agent", igoutuUserAgent)
	if accept != "" {
		req.Header.Set("Accept", accept)
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, 0, nil, err
	}
	defer resp.Body.Close()

	body, readErr := io.ReadAll(io.LimitReader(resp.Body, maxBytes+1))
	if readErr != nil {
		return nil, resp.StatusCode, resp.Header, readErr
	}
	if int64(len(body)) > maxBytes {
		return nil, resp.StatusCode, resp.Header, errors.New("upstream response too large")
	}
	return body, resp.StatusCode, resp.Header, nil
}

func (a *IconifyIcon) fetchUpstreamBytes(ctx context.Context, rawURL, accept string, maxBytes int64) ([]byte, int, error) {
	client := a.httpClient()
	attempts := a.upstreamAttempts()

	var lastErr error
	var lastStatus int
	for i := 0; i < attempts; i++ {
		body, status, header, err := a.doUpstreamRequest(ctx, client, rawURL, accept, maxBytes)
		if err != nil {
			lastErr = err
			lastStatus = status
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) || err.Error() == "upstream response too large" {
				return nil, status, err
			}
			if i+1 < attempts {
				if sleepErr := sleepWithContext(ctx, 150*time.Millisecond); sleepErr != nil {
					return nil, status, sleepErr
				}
			}
			continue
		}
		if status >= 200 && status < 300 {
			return body, status, nil
		}
		lastStatus = status
		if status == http.StatusTooManyRequests {
			// 主动清理空闲连接，避免多节点出口环境下持续黏在触发 Cloudflare 1015 的连接上
			a.resetIdleConnections()
			retryAfter, hasRA := parseRetryAfterSeconds(header.Get("Retry-After"))
			lastErr = fmt.Errorf("%w: upstream status %d", errIconifyRateLimited, status)
			// 仅当 Retry-After 极短（<=2s）时才退避重试一次，严禁无等待原地重放放大限流
			if i+1 < attempts && hasRA && retryAfter <= iconifyMaxRetryAfterWait {
				if sleepErr := sleepWithContext(ctx, retryAfter); sleepErr != nil {
					return nil, status, sleepErr
				}
				continue
			}
			a.markRateLimited(retryAfter)
			return body, status, lastErr
		}
		lastErr = fmt.Errorf("upstream status %d", status)
		if status >= 400 && status < 500 {
			return body, status, lastErr
		}
		if i+1 < attempts {
			if sleepErr := sleepWithContext(ctx, 150*time.Millisecond); sleepErr != nil {
				return nil, status, sleepErr
			}
		}
	}

	if lastErr != nil {
		return nil, lastStatus, lastErr
	}
	return nil, lastStatus, fmt.Errorf("upstream status %d", lastStatus)
}

type iconifyJSONIcon struct {
	Body   string   `json:"body"`
	Left   *float64 `json:"left,omitempty"`
	Top    *float64 `json:"top,omitempty"`
	Width  *float64 `json:"width,omitempty"`
	Height *float64 `json:"height,omitempty"`
	Rotate *int     `json:"rotate,omitempty"`
	HFlip  *bool    `json:"hFlip,omitempty"`
	VFlip  *bool    `json:"vFlip,omitempty"`
}

type iconifyJSONAlias struct {
	Parent string   `json:"parent"`
	Left   *float64 `json:"left,omitempty"`
	Top    *float64 `json:"top,omitempty"`
	Width  *float64 `json:"width,omitempty"`
	Height *float64 `json:"height,omitempty"`
	Rotate *int     `json:"rotate,omitempty"`
	HFlip  *bool    `json:"hFlip,omitempty"`
	VFlip  *bool    `json:"vFlip,omitempty"`
}

type iconifyIconSetJSON struct {
	Prefix   string                      `json:"prefix"`
	Icons    map[string]iconifyJSONIcon  `json:"icons"`
	Aliases  map[string]iconifyJSONAlias `json:"aliases"`
	NotFound []string                    `json:"not_found"`
	Left     *float64                    `json:"left,omitempty"`
	Top      *float64                    `json:"top,omitempty"`
	Width    *float64                    `json:"width,omitempty"`
	Height   *float64                    `json:"height,omitempty"`
	Rotate   *int                        `json:"rotate,omitempty"`
	HFlip    *bool                       `json:"hFlip,omitempty"`
	VFlip    *bool                       `json:"vFlip,omitempty"`
}

func formatSVGNum(v float64) string {
	if v == 0 {
		return "0"
	}
	return strconv.FormatFloat(v, 'f', -1, 64)
}

func buildIconifySVG(set *iconifyIconSetJSON, name string) ([]byte, error) {
	if set == nil {
		return nil, errIconifyJSONUnavailable
	}

	var baseIcon iconifyJSONIcon
	var aliasChain []iconifyJSONAlias
	if icon, ok := set.Icons[name]; ok {
		baseIcon = icon
	} else if _, ok := set.Aliases[name]; ok {
		visited := map[string]struct{}{name: {}}
		curr := name
		found := false
		for depth := 0; depth < iconifyAliasMaxDepth; depth++ {
			alias, exists := set.Aliases[curr]
			if !exists || alias.Parent == "" {
				break
			}
			aliasChain = append(aliasChain, alias)
			parent := alias.Parent
			if icon, ok := set.Icons[parent]; ok {
				baseIcon = icon
				found = true
				break
			}
			if _, seen := visited[parent]; seen {
				return nil, errIconifyJSONUnavailable
			}
			visited[parent] = struct{}{}
			curr = parent
		}
		if !found {
			return nil, errIconifyJSONUnavailable
		}
	} else {
		for _, nf := range set.NotFound {
			if strings.EqualFold(strings.TrimSpace(nf), name) {
				return nil, errIconifyNotFound
			}
		}
		return nil, errIconifyJSONUnavailable
	}

	body := strings.TrimSpace(baseIcon.Body)
	if body == "" {
		return nil, errIconifyJSONUnavailable
	}

	left, top := 0.0, 0.0
	width, height := 16.0, 16.0
	rotate := 0
	hFlip, vFlip := false, false

	applyOverride := func(l, t, w, h *float64, r *int, hf, vf *bool) {
		if l != nil {
			left = *l
		}
		if t != nil {
			top = *t
		}
		if w != nil {
			width = *w
		}
		if h != nil {
			height = *h
		}
		if r != nil {
			rotate = ((*r % 4) + 4) % 4
		}
		if hf != nil {
			hFlip = *hf
		}
		if vf != nil {
			vFlip = *vf
		}
	}

	applyAlias := func(l, t, w, h *float64, r *int, hf, vf *bool) {
		if l != nil {
			left = *l
		}
		if t != nil {
			top = *t
		}
		if w != nil {
			width = *w
		}
		if h != nil {
			height = *h
		}
		if r != nil {
			rotate = ((rotate + *r) % 4 + 4) % 4
		}
		if hf != nil && *hf {
			hFlip = !hFlip
		}
		if vf != nil && *vf {
			vFlip = !vFlip
		}
	}

	applyOverride(set.Left, set.Top, set.Width, set.Height, set.Rotate, set.HFlip, set.VFlip)
	applyOverride(baseIcon.Left, baseIcon.Top, baseIcon.Width, baseIcon.Height, baseIcon.Rotate, baseIcon.HFlip, baseIcon.VFlip)
	for i := len(aliasChain) - 1; i >= 0; i-- {
		al := aliasChain[i]
		applyAlias(al.Left, al.Top, al.Width, al.Height, al.Rotate, al.HFlip, al.VFlip)
	}

	if math.IsNaN(left) || math.IsInf(left, 0) || math.Abs(left) > iconifyMaxCoord ||
		math.IsNaN(top) || math.IsInf(top, 0) || math.Abs(top) > iconifyMaxCoord ||
		math.IsNaN(width) || math.IsInf(width, 0) || width <= 0 || width > iconifyMaxCoord ||
		math.IsNaN(height) || math.IsInf(height, 0) || height <= 0 || height > iconifyMaxCoord {
		return nil, errIconifyJSONUnavailable
	}

	rotate = ((rotate % 4) + 4) % 4
	if hFlip && vFlip {
		rotate = (rotate + 2) % 4
		hFlip = false
		vFlip = false
	}

	vbLeft, vbTop := left, top
	boxWidth, boxHeight := width, height
	content := body

	if rotate != 0 || hFlip || vFlip {
		transforms := make([]string, 0, 3)
		switch rotate {
		case 1:
			transforms = append(transforms, fmt.Sprintf("translate(%s 0) rotate(90)", formatSVGNum(height)))
			boxWidth, boxHeight = height, width
		case 2:
			transforms = append(transforms, fmt.Sprintf("translate(%s %s) rotate(180)", formatSVGNum(width), formatSVGNum(height)))
		case 3:
			transforms = append(transforms, fmt.Sprintf("translate(0 %s) rotate(-90)", formatSVGNum(width)))
			boxWidth, boxHeight = height, width
		}
		if hFlip {
			transforms = append(transforms, fmt.Sprintf("translate(%s 0) scale(-1 1)", formatSVGNum(width)))
		} else if vFlip {
			transforms = append(transforms, fmt.Sprintf("translate(0 %s) scale(1 -1)", formatSVGNum(height)))
		}
		if left != 0 || top != 0 {
			transforms = append(transforms, fmt.Sprintf("translate(%s %s)", formatSVGNum(-left), formatSVGNum(-top)))
		}
		vbLeft, vbTop = 0, 0
		content = fmt.Sprintf(`<g transform="%s">%s</g>`, strings.Join(transforms, " "), body)
	}

	outWidth := math.Round((float64(iconifySVGHeight)*boxWidth/boxHeight)*100) / 100
	if outWidth <= 0 || math.IsNaN(outWidth) || math.IsInf(outWidth, 0) {
		return nil, errIconifyJSONUnavailable
	}

	raw := []byte(fmt.Sprintf(
		`<svg xmlns="http://www.w3.org/2000/svg" width="%s" height="%d" viewBox="%s %s %s %s">%s</svg>`,
		formatSVGNum(outWidth),
		iconifySVGHeight,
		formatSVGNum(vbLeft),
		formatSVGNum(vbTop),
		formatSVGNum(boxWidth),
		formatSVGNum(boxHeight),
		content,
	))
	if !isSafeIconifySVG(raw) {
		return nil, errIconifyUnsafeSVG
	}
	return raw, nil
}

func normalizeSVGCheckValue(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		ch := s[i]
		if ch <= 0x20 || ch == 0x7f {
			continue
		}
		if ch >= 'A' && ch <= 'Z' {
			ch += 'a' - 'A'
		}
		b.WriteByte(ch)
	}
	return b.String()
}

func hasUnsafeCSSURL(val string) bool {
	lower := strings.ToLower(val)
	idx := 0
	for {
		pos := strings.Index(lower[idx:], "url(")
		if pos < 0 {
			return false
		}
		start := idx + pos + 4
		end := strings.IndexByte(lower[start:], ')')
		if end < 0 {
			return true
		}
		inner := strings.TrimSpace(val[start : start+end])
		inner = strings.Trim(inner, `"'`)
		inner = strings.TrimSpace(inner)
		if !strings.HasPrefix(inner, "#") {
			return true
		}
		idx = start + end + 1
	}
}

func isSafeIconifySVG(raw []byte) bool {
	if len(raw) == 0 || len(raw) > iconifyMaxSVGBytes || !siteFavicon.IsSafeSVGContent(raw) {
		return false
	}
	return validateIconifySVGXML(raw) == nil
}

// validateIconifySVGXML 使用 encoding/xml 对 SVG 做严格词法/结构校验（自动解码 XML 实体并校验完整闭合），
// 防止字符实体混淆 XSS、未闭合标签逃逸、外部资源引用及危险内联样式进入持久化落盘路径。
func validateIconifySVGXML(raw []byte) error {
	dec := xml.NewDecoder(bytes.NewReader(raw))
	dec.Strict = true

	rootCount := 0
	depth := 0
	inStyle := false

	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return err
		}

		switch t := tok.(type) {
		case xml.Directive:
			return errIconifyUnsafeSVG
		case xml.ProcInst:
			if !strings.EqualFold(strings.TrimSpace(t.Target), "xml") {
				return errIconifyUnsafeSVG
			}
		case xml.StartElement:
			tag := strings.ToLower(strings.TrimSpace(t.Name.Local))
			if depth == 0 {
				rootCount++
				if rootCount != 1 || tag != "svg" {
					return errIconifyUnsafeSVG
				}
			}
			depth++

			switch tag {
			case "script", "foreignobject", "iframe", "object", "embed", "applet", "meta", "link", "base", "form", "input", "audio", "video":
				return errIconifyUnsafeSVG
			case "style":
				inStyle = true
			}

			for _, attr := range t.Attr {
				attrName := strings.ToLower(strings.TrimSpace(attr.Name.Local))
				if strings.HasPrefix(attrName, "on") {
					return errIconifyUnsafeSVG
				}
				normVal := normalizeSVGCheckValue(attr.Value)
				if strings.Contains(normVal, "javascript:") ||
					strings.Contains(normVal, "vbscript:") ||
					strings.Contains(normVal, "data:text/html") ||
					strings.Contains(normVal, "data:image/svg") ||
					strings.Contains(normVal, "expression(") {
					return errIconifyUnsafeSVG
				}
				if attrName == "href" || attrName == "src" {
					trimmed := strings.TrimSpace(attr.Value)
					if trimmed != "" && !strings.HasPrefix(trimmed, "#") {
						return errIconifyUnsafeSVG
					}
				}
				if attrName == "style" && strings.Contains(normVal, "@import") {
					return errIconifyUnsafeSVG
				}
				if hasUnsafeCSSURL(attr.Value) {
					return errIconifyUnsafeSVG
				}
			}
		case xml.EndElement:
			depth--
			if strings.EqualFold(t.Name.Local, "style") {
				inStyle = false
			}
		case xml.CharData:
			if depth == 0 {
				if len(bytes.TrimSpace(t)) > 0 {
					return errIconifyUnsafeSVG
				}
			} else if inStyle {
				text := string(t)
				norm := normalizeSVGCheckValue(text)
				if strings.Contains(norm, "@import") ||
					strings.Contains(norm, "expression(") ||
					strings.Contains(norm, "javascript:") ||
					strings.Contains(norm, "vbscript:") ||
					strings.Contains(norm, "behavior:") ||
					strings.Contains(norm, "-moz-binding") ||
					hasUnsafeCSSURL(text) {
					return errIconifyUnsafeSVG
				}
			}
		}
	}

	if rootCount != 1 || depth != 0 {
		return errIconifyUnsafeSVG
	}
	return nil
}

func (a *IconifyIcon) fetchIconSetJSON(ctx context.Context, prefix string, names []string) (*iconifyIconSetJSON, error) {
	if a.isRateLimited() {
		return nil, errIconifyRateLimited
	}
	body, status, err := a.fetchUpstreamBytes(ctx, iconifyJSONURL(prefix, names), "application/json", iconifyBatchMaxBytes)
	if err != nil {
		if errors.Is(err, errIconifyRateLimited) || status == http.StatusTooManyRequests {
			return nil, errIconifyRateLimited
		}
		return nil, errIconifyJSONUnavailable
	}
	var set iconifyIconSetJSON
	if err := json.Unmarshal(body, &set); err != nil {
		return nil, errIconifyJSONUnavailable
	}
	if set.Prefix == "" && len(set.Icons) == 0 && len(set.Aliases) == 0 && len(set.NotFound) == 0 {
		return nil, errIconifyJSONUnavailable
	}
	return &set, nil
}

type iconifyBatchItem struct {
	name string
	key  string
	call *igoutuInFlightCall
}

type iconifyBatchGroup struct {
	prefix string
	items  []iconifyBatchItem
}

func (a *IconifyIcon) finishBatch(items []iconifyBatchItem, results map[string][]byte, errs map[string]error, fallbackErr error) {
	now := time.Now()
	for _, item := range items {
		if data, ok := results[item.name]; ok && len(data) > 0 {
			a.cache.set(item.key, data, now)
			item.call.data = data
		} else if itemErr, ok := errs[item.name]; ok && itemErr != nil {
			item.call.err = itemErr
		} else if fallbackErr != nil {
			item.call.err = fallbackErr
		} else {
			item.call.err = errIconifyJSONUnavailable
		}
	}

	a.flightMu.Lock()
	for _, item := range items {
		if a.inFlight[item.key] == item.call {
			delete(a.inFlight, item.key)
		}
	}
	a.flightMu.Unlock()

	for _, item := range items {
		close(item.call.done)
	}
}

func (a *IconifyIcon) runPrefetchBatch(bgCtx context.Context, batch iconifyBatchGroup) {
	finished := false
	defer func() {
		if r := recover(); r != nil && !finished {
			a.finishBatch(batch.items, nil, nil, fmt.Errorf("iconify prefetch panic: %v", r))
			finished = true
		} else if !finished {
			a.finishBatch(batch.items, nil, nil, errIconifyJSONUnavailable)
		}
	}()

	if a.isRateLimited() {
		a.finishBatch(batch.items, nil, nil, errIconifyRateLimited)
		finished = true
		return
	}

	names := make([]string, len(batch.items))
	for idx, it := range batch.items {
		names[idx] = it.name
	}
	set, err := a.fetchIconSetJSON(bgCtx, batch.prefix, names)
	if err != nil {
		a.finishBatch(batch.items, nil, nil, err)
		finished = true
		return
	}
	results := make(map[string][]byte, len(batch.items))
	errs := make(map[string]error)
	for _, it := range batch.items {
		svg, buildErr := buildIconifySVG(set, it.name)
		if buildErr != nil {
			errs[it.name] = buildErr
		} else {
			results[it.name] = svg
		}
	}
	a.finishBatch(batch.items, results, errs, nil)
	finished = true
}

// prefetchIcons 按 prefix 合并并通过 /{prefix}.json?icons=... 批量预热缓存，避免搜索结果触发大量并发 .svg 请求命中 Cloudflare 1015 限流
func (a *IconifyIcon) prefetchIcons(waitCtx context.Context, pairs [][2]string) {
	a.initOnce()
	if len(pairs) == 0 || a.isRateLimited() {
		return
	}

	now := time.Now()
	type groupBuf struct {
		prefix string
		items  []iconifyBatchItem
	}
	groupOrder := make([]*groupBuf, 0, 8)
	groupByPrefix := make(map[string]*groupBuf, 8)

	a.flightMu.Lock()
	for _, pair := range pairs {
		prefix, name := pair[0], pair[1]
		cacheKey := prefix + ":" + name
		if _, ok := a.cache.get(cacheKey, now); ok {
			continue
		}
		if _, waiting := a.inFlight[cacheKey]; waiting {
			continue
		}
		call := &igoutuInFlightCall{done: make(chan struct{})}
		a.inFlight[cacheKey] = call

		gb, ok := groupByPrefix[prefix]
		if !ok {
			gb = &groupBuf{prefix: prefix}
			groupByPrefix[prefix] = gb
			groupOrder = append(groupOrder, gb)
		}
		gb.items = append(gb.items, iconifyBatchItem{
			name: name,
			key:  cacheKey,
			call: call,
		})
	}
	a.flightMu.Unlock()

	batches := make([]iconifyBatchGroup, 0, len(groupOrder))
	for _, gb := range groupOrder {
		var chunk []iconifyBatchItem
		queryLen := 0
		for _, item := range gb.items {
			addLen := len(item.name) + 1
			if len(chunk) > 0 && (len(chunk) >= iconifyBatchMaxIcons || queryLen+addLen > iconifyBatchMaxQueryLen) {
				batches = append(batches, iconifyBatchGroup{prefix: gb.prefix, items: chunk})
				chunk = nil
				queryLen = 0
			}
			chunk = append(chunk, item)
			queryLen += addLen
		}
		if len(chunk) > 0 {
			batches = append(batches, iconifyBatchGroup{prefix: gb.prefix, items: chunk})
		}
	}

	if len(batches) == 0 {
		return
	}

	allDone := make(chan struct{})
	go func() {
		defer close(allDone)
		bgCtx, cancel := context.WithTimeout(context.Background(), iconifyPrefetchTimeout)
		defer cancel()

		jobs := make(chan iconifyBatchGroup, len(batches))
		for _, b := range batches {
			jobs <- b
		}
		close(jobs)

		workers := iconifyPrefetchWorkers
		if len(batches) < workers {
			workers = len(batches)
		}

		var wg sync.WaitGroup
		for i := 0; i < workers; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for batch := range jobs {
					a.runPrefetchBatch(bgCtx, batch)
				}
			}()
		}
		wg.Wait()
	}()

	timer := time.NewTimer(iconifySearchPrefetchWait)
	defer timer.Stop()
	select {
	case <-allDone:
	case <-timer.C:
	case <-waitCtx.Done():
	}
}

func (a *IconifyIcon) fetchSingleSVG(ctx context.Context, prefix, name string, tryJSON bool) ([]byte, error) {
	if a.isRateLimited() {
		return nil, errIconifyRateLimited
	}
	if tryJSON {
		set, err := a.fetchIconSetJSON(ctx, prefix, []string{name})
		if err == nil {
			svg, buildErr := buildIconifySVG(set, name)
			if buildErr == nil {
				return svg, nil
			}
			if errors.Is(buildErr, errIconifyNotFound) || errors.Is(buildErr, errIconifyUnsafeSVG) {
				return nil, buildErr
			}
		} else if errors.Is(err, errIconifyRateLimited) {
			return nil, errIconifyRateLimited
		}
	}

	if a.isRateLimited() {
		return nil, errIconifyRateLimited
	}
	body, status, err := a.fetchUpstreamBytes(ctx, iconifySVGURL(prefix, name), "image/svg+xml,*/*;q=0.8", iconifyMaxSVGBytes)
	if err != nil {
		if status == http.StatusNotFound {
			return nil, errIconifyNotFound
		}
		if errors.Is(err, errIconifyRateLimited) || status == http.StatusTooManyRequests {
			return nil, errIconifyRateLimited
		}
		return nil, fmt.Errorf("拉取 Iconify 图标失败: %w", err)
	}
	if !isSafeIconifySVG(body) {
		return nil, errIconifyUnsafeSVG
	}
	return body, nil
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

	for attempt := 0; attempt < 2; attempt++ {
		a.flightMu.Lock()
		call, waiting := a.inFlight[cacheKey]
		if !waiting {
			if cached, ok := a.cache.get(cacheKey, time.Now()); ok {
				a.flightMu.Unlock()
				return cached, nil
			}
			call = &igoutuInFlightCall{done: make(chan struct{})}
			a.inFlight[cacheKey] = call
			a.flightMu.Unlock()

			// 使用独立于调用方的超时上下文执行上游拉取，防止单个客户端断连取消污染其它并发等待者
			tryJSON := attempt == 0
			go func(c *igoutuInFlightCall) {
				defer func() {
					if r := recover(); r != nil {
						c.err = fmt.Errorf("iconify fetch panic: %v", r)
					}
					a.flightMu.Lock()
					if a.inFlight[cacheKey] == c {
						delete(a.inFlight, cacheKey)
					}
					a.flightMu.Unlock()
					close(c.done)
				}()
				bgCtx, cancel := context.WithTimeout(context.Background(), iconifyRequestTimeout)
				defer cancel()
				data, err := a.fetchSingleSVG(bgCtx, prefix, name, tryJSON)
				if err != nil {
					c.err = err
					return
				}
				a.cache.set(cacheKey, data, time.Now())
				c.data = data
			}(call)
		} else {
			a.flightMu.Unlock()
		}

		select {
		case <-call.done:
			if call.err == nil {
				cp := make([]byte, len(call.data))
				copy(cp, call.data)
				return cp, nil
			}
			if attempt == 0 && errors.Is(call.err, errIconifyJSONUnavailable) {
				if cached, ok := a.cache.get(cacheKey, time.Now()); ok {
					return cached, nil
				}
				continue
			}
			return nil, call.err
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}

	return nil, errors.New("拉取 Iconify 图标失败")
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
	prefetchPairs := make([][2]string, 0, len(parsed.Icons))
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
		prefetchPairs = append(prefetchPairs, [2]string{prefix, name})
	}

	a.prefetchIcons(c.Request.Context(), prefetchPairs)

	apiReturn.SuccessData(c, gin.H{
		"query": q,
		"total": parsed.Total,
		"items": items,
	})
}

// GET /api/panel/icon/iconify/preview/:prefix/:name
func (a *IconifyIcon) Preview(c *gin.Context) {
	if !a.allowPreviewHit(c.ClientIP(), time.Now()) {
		c.Header("Cache-Control", "no-store")
		c.String(http.StatusTooManyRequests, "rate limit exceeded")
		return
	}
	prefix := strings.ToLower(strings.TrimSpace(c.Param("prefix")))
	name := strings.ToLower(strings.TrimSpace(c.Param("name")))
	if !isValidIconifySegment(prefix) || !isValidIconifySegment(name) {
		c.Header("Cache-Control", "no-store")
		c.String(http.StatusBadRequest, "invalid icon identifier")
		return
	}
	raw, err := a.fetchSVG(c.Request.Context(), prefix, name)
	if err != nil {
		c.Header("Cache-Control", "no-store")
		if errors.Is(err, errIconifyNotFound) {
			c.String(http.StatusNotFound, "icon not found")
			return
		}
		if errors.Is(err, errIconifyRateLimited) {
			retrySec := int(math.Ceil(a.rateLimitRemaining(time.Now()).Seconds()))
			if retrySec < 1 {
				retrySec = int(iconifyRateLimitMinCooldown / time.Second)
			}
			c.Header("Retry-After", strconv.Itoa(retrySec))
			c.String(http.StatusServiceUnavailable, "preview rate limited")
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
