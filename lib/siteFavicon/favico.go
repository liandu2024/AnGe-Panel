package siteFavicon

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/PuerkitoBio/goquery"
)

const (
	faviconHTTPTimeout = 8 * time.Second
	faviconMaxHTMLSize = 512 * 1024
	faviconUserAgent   = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/122.0.0.0 Safari/537.36"
)

var (
	reDangerousSVG = regexp.MustCompile(`(?is)<\s*(script|foreignobject|iframe|object|embed)\b|javascript\s*:|vbscript\s*:|\bon[a-z]+\s*=`)
	reCSSURL       = regexp.MustCompile(`(?i)url\s*\(\s*['"]?\s*([^)'"]+)`)
	safeClientOnce sync.Once
	safeClientInst *http.Client

	extraBlockedCIDRs = mustParseCIDRs([]string{
		"100.64.0.0/10",  // CGNAT & 阿里云 ECS 元数据 100.100.100.200
		"192.0.0.0/24",   // IETF 协议保留段
		"198.18.0.0/15",  // 基准测试保留段
		"fc00::/7",       // IPv6 ULA 私有地址
		"64:ff9b::/96",   // IPv4/IPv6 NAT64 转换段
		"100::/64",       // IPv6 Discard-Only
	})
)

func mustParseCIDRs(cidrs []string) []*net.IPNet {
	nets := make([]*net.IPNet, 0, len(cidrs))
	for _, raw := range cidrs {
		if _, ipNet, err := net.ParseCIDR(raw); err == nil {
			nets = append(nets, ipNet)
		}
	}
	return nets
}

// isBlockedRemoteIP 阻断回环、链路本地/云元数据（169.254.0.0/16, 100.64.0.0/10, fe80::/10）、IPv6 ULA（fc00::/7）、组播与未指定地址，防止 SSRF 与云元数据泄露。
// 为兼容家庭/企业内网自部署 NAS 面板，保留 RFC1918 局域网地址访问能力。
func isBlockedRemoteIP(ip net.IP) bool {
	if ip == nil {
		return true
	}
	if ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsMulticast() || ip.IsUnspecified() {
		return true
	}
	// 显式阻断 IPv4 0.0.0.0/8 与 169.254.0.0/16（含 AWS/GCP/Alibaba 元数据 169.254.169.254）
	if ip4 := ip.To4(); ip4 != nil {
		if ip4[0] == 0 || (ip4[0] == 169 && ip4[1] == 254) {
			return true
		}
	}
	for _, cidr := range extraBlockedCIDRs {
		if cidr.Contains(ip) {
			return true
		}
	}
	return false
}

func safeDialContext(ctx context.Context, network, addr string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, err
	}
	ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil {
		return nil, err
	}
	if len(ips) == 0 {
		return nil, errors.New("unable to resolve target host")
	}
	// 先校验全部解析结果均非受阻地址（防止多记录 DNS 混入云元数据/回环）
	allowedIPs := make([]net.IP, 0, len(ips))
	for _, ipAddr := range ips {
		if isBlockedRemoteIP(ipAddr.IP) {
			return nil, fmt.Errorf("blocked remote ip: %s", ipAddr.IP.String())
		}
		allowedIPs = append(allowedIPs, ipAddr.IP)
	}
	dialer := &net.Dialer{
		Timeout:   5 * time.Second,
		KeepAlive: 30 * time.Second,
	}
	// 逐个尝试已验证安全的 IP（兼容无 IPv6 出口容器在 AAAA 不可达时自动回退至 IPv4）
	var lastErr error
	for _, ip := range allowedIPs {
		conn, dialErr := dialer.DialContext(ctx, network, net.JoinHostPort(ip.String(), port))
		if dialErr == nil {
			return conn, nil
		}
		lastErr = dialErr
	}
	if lastErr != nil {
		return nil, lastErr
	}
	return nil, errors.New("unable to dial target host")
}

// SafeHTTPClient 返回全站共享的防 SSRF（阻断回环/云元数据/DNS 重绑定）单例 HTTP 客户端
func SafeHTTPClient() *http.Client {
	safeClientOnce.Do(func() {
		transport := &http.Transport{
			DialContext:           safeDialContext,
			TLSHandshakeTimeout:   5 * time.Second,
			ResponseHeaderTimeout: 6 * time.Second,
			IdleConnTimeout:       30 * time.Second,
			MaxIdleConns:          32,
			MaxIdleConnsPerHost:   8,
		}
		safeClientInst = &http.Client{
			Timeout:   faviconHTTPTimeout,
			Transport: transport,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if len(via) >= 5 {
					return errors.New("too many redirects")
				}
				if req.URL.Scheme != "http" && req.URL.Scheme != "https" {
					return errors.New("unsupported redirect scheme")
				}
				return nil
			},
		}
	})
	return safeClientInst
}

func IsHTTPURL(rawURL string) bool {
	httpPattern := `^(http://|https://|//)`
	match, err := regexp.MatchString(httpPattern, rawURL)
	if err != nil {
		return false
	}
	return match
}

func ValidateTargetURL(rawURL string) (*url.URL, error) {
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return nil, err
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return nil, errors.New("only http and https urls are supported")
	}
	if parsed.Host == "" {
		return nil, errors.New("missing url host")
	}
	return parsed, nil
}

func resolveIconURL(baseURL *url.URL, href string) string {
	href = strings.TrimSpace(href)
	if href == "" {
		return ""
	}
	ref, err := url.Parse(href)
	if err != nil {
		return ""
	}
	resolved := baseURL.ResolveReference(ref)
	if resolved.Scheme != "http" && resolved.Scheme != "https" {
		return ""
	}
	return resolved.String()
}

// SiteIconCandidate 描述从目标站点及公共图标源解析出的单个候选图标
type SiteIconCandidate struct {
	URL      string
	Label    string
	Source   string
	Priority int
}

// IsPublicHostname 判断主机名是否为适合使用公网 Favicon 兜底服务的公网域名（严格排除 IP、localhost 及内网私有后缀）
func IsPublicHostname(host string) bool {
	h := strings.ToLower(strings.TrimSpace(host))
	if h == "" {
		return false
	}
	if strings.Contains(h, ":") {
		if parsedHost, _, err := net.SplitHostPort(h); err == nil {
			h = parsedHost
		}
	}
	h = strings.Trim(h, "[]")
	if h == "" || h == "localhost" || !strings.Contains(h, ".") {
		return false
	}
	if net.ParseIP(h) != nil {
		return false
	}
	for _, suffix := range []string{".local", ".lan", ".internal", ".home", ".home.arpa", ".localhost", ".localdomain", ".intranet", ".corp"} {
		if strings.HasSuffix(h, suffix) {
			return false
		}
	}
	return true
}

func parseSizesScore(sizes string) (int, string) {
	s := strings.ToLower(strings.TrimSpace(sizes))
	if s == "" {
		return 0, ""
	}
	if s == "any" {
		return 512, "SVG"
	}
	best := 0
	bestLabel := ""
	for _, token := range strings.Fields(s) {
		parts := strings.Split(token, "x")
		if len(parts) != 2 {
			continue
		}
		w, errW := strconv.Atoi(parts[0])
		h, errH := strconv.Atoi(parts[1])
		if errW == nil && errH == nil && w > 0 && h > 0 {
			dim := w
			if h > dim {
				dim = h
			}
			if dim > best {
				best = dim
				bestLabel = fmt.Sprintf("%dx%d", w, h)
			}
		}
	}
	return best, bestLabel
}

// FetchPageIconsWithClient 单次拉取目标页 HTML 并解析全部站点图标候选（附带根路径及公网高清源兜底）
func FetchPageIconsWithClient(ctx context.Context, client *http.Client, urlStr string) (pageTitle string, candidates []SiteIconCandidate) {
	parsedBase, err := ValidateTargetURL(urlStr)
	if err != nil {
		return "", nil
	}
	if client == nil {
		client = SafeHTTPClient()
	}

	seen := make(map[string]struct{})
	addCandidate := func(u, label, source string, prio int) {
		u = strings.TrimSpace(u)
		if u == "" {
			return
		}
		if _, ok := seen[u]; ok {
			return
		}
		seen[u] = struct{}{}
		candidates = append(candidates, SiteIconCandidate{
			URL:      u,
			Label:    label,
			Source:   source,
			Priority: prio,
		})
	}

	reqCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, parsedBase.String(), nil)
	if err == nil {
		req.Header.Set("User-Agent", faviconUserAgent)
		req.Header.Set("Accept", "text/html,application/xhtml+xml,*/*;q=0.8")
		if resp, doErr := client.Do(req); doErr == nil {
			body, readErr := io.ReadAll(io.LimitReader(resp.Body, faviconMaxHTMLSize))
			_ = resp.Body.Close()
			if readErr == nil && resp.StatusCode >= 200 && resp.StatusCode < 400 {
				if doc, parseErr := goquery.NewDocumentFromReader(bytes.NewReader(body)); parseErr == nil {
					pageTitle = strings.TrimSpace(doc.Find("title").First().Text())
					doc.Find("link").Each(func(_ int, s *goquery.Selection) {
						relRaw, _ := s.Attr("rel")
						href, _ := s.Attr("href")
						rel := strings.ToLower(strings.TrimSpace(relRaw))
						if !strings.Contains(rel, "icon") || strings.TrimSpace(href) == "" {
							return
						}
						resolved := resolveIconURL(parsedBase, href)
						if resolved == "" {
							return
						}
						typeAttr, _ := s.Attr("type")
						sizesAttr, _ := s.Attr("sizes")
						dim, sizeLabel := parseSizesScore(sizesAttr)
						isSVG := strings.Contains(strings.ToLower(typeAttr), "svg") || strings.HasSuffix(strings.ToLower(strings.SplitN(resolved, "?", 2)[0]), ".svg")
						isApple := strings.Contains(rel, "apple-touch-icon")

						prio := 50
						label := "站点图标"
						source := "HTML"
						if isSVG {
							prio = 100
							label = "SVG 矢量"
							source = "HTML"
						} else if isApple {
							prio = 90
							label = "Apple 图标"
							source = "HTML"
							if sizeLabel != "" {
								label = sizeLabel
							}
						} else if dim >= 96 {
							prio = 85
							label = sizeLabel
						} else if dim > 0 {
							prio = 60 + dim/10
							label = sizeLabel
						}
						addCandidate(resolved, label, source, prio)
					})
					doc.Find(`meta[name="msapplication-TileImage"]`).Each(func(_ int, s *goquery.Selection) {
						if content, ok := s.Attr("content"); ok && strings.TrimSpace(content) != "" {
							if resolved := resolveIconURL(parsedBase, content); resolved != "" {
								addCandidate(resolved, "Tile 图标", "HTML", 78)
							}
						}
					})
				}
			}
		}
	}
	cancel()

	// 站点根路径常见高清图标兜底
	origin := parsedBase.Scheme + "://" + parsedBase.Host
	addCandidate(origin+"/apple-touch-icon.png", "Apple 图标", "站点根路径", 72)
	addCandidate(origin+"/favicon.svg", "SVG 图标", "站点根路径", 70)
	addCandidate(origin+"/favicon.ico", "favicon.ico", "站点根路径", 55)

	// 仅公网标准域名启用第三方高清图标源（防 Cloudflare 盾阻断抓取，且绝不泄露内网地址）
	hostname := parsedBase.Hostname()
	if IsPublicHostname(hostname) {
		escaped := url.QueryEscape(hostname)
		addCandidate("https://www.google.com/s2/favicons?domain="+escaped+"&sz=128", "高清 128px", "Google", 68)
		addCandidate("https://icons.duckduckgo.com/ip3/"+url.PathEscape(hostname)+".ico", "站点图标", "DuckDuckGo", 62)
		addCandidate("https://favicon.im/"+url.PathEscape(hostname)+"?larger=true", "高清源", "Favicon.im", 60)
	}

	// 按优先级降序稳定排序（切片极短，直接冒泡/插入即可避免额外 import）
	for i := 1; i < len(candidates); i++ {
		cur := candidates[i]
		j := i - 1
		for j >= 0 && candidates[j].Priority < cur.Priority {
			candidates[j+1] = candidates[j]
			j--
		}
		candidates[j+1] = cur
	}

	if len(candidates) > 12 {
		candidates = candidates[:12]
	}
	return pageTitle, candidates
}

// FetchPageMeta 单次拉取目标页 HTML 并同时提取页面标题与最佳图标 URL（带 /favicon.ico 兜底），避免重复抓取 HTML
func FetchPageMeta(urlStr string) (pageTitle string, iconURL string) {
	parsedBase, err := ValidateTargetURL(urlStr)
	if err != nil {
		return "", ""
	}

	client := SafeHTTPClient()
	req, err := http.NewRequest(http.MethodGet, parsedBase.String(), nil)
	if err == nil {
		req.Header.Set("User-Agent", faviconUserAgent)
		if resp, doErr := client.Do(req); doErr == nil {
			body, readErr := io.ReadAll(io.LimitReader(resp.Body, faviconMaxHTMLSize))
			_ = resp.Body.Close()
			if readErr == nil && resp.StatusCode >= 200 && resp.StatusCode < 400 {
				if doc, parseErr := goquery.NewDocumentFromReader(bytes.NewReader(body)); parseErr == nil {
					pageTitle = strings.TrimSpace(doc.Find("title").First().Text())
					doc.Find("link").EachWithBreak(func(_ int, s *goquery.Selection) bool {
						rel, _ := s.Attr("rel")
						href, _ := s.Attr("href")
						if strings.Contains(strings.ToLower(rel), "icon") && strings.TrimSpace(href) != "" {
							if resolved := resolveIconURL(parsedBase, href); resolved != "" {
								iconURL = resolved
								return false
							}
						}
						return true
					})
				}
			}
		}
	}

	if iconURL == "" {
		fallback := parsedBase.Scheme + "://" + parsedBase.Host + "/favicon.ico"
		if probeRemoteExists(fallback) {
			iconURL = fallback
		} else if IsPublicHostname(parsedBase.Hostname()) {
			googleFallback := "https://www.google.com/s2/favicons?domain=" + url.QueryEscape(parsedBase.Hostname()) + "&sz=128"
			if probeRemoteExists(googleFallback) {
				iconURL = googleFallback
			}
		}
	}
	return pageTitle, iconURL
}

func probeRemoteExists(targetURL string) bool {
	if _, err := ValidateTargetURL(targetURL); err != nil {
		return false
	}
	client := SafeHTTPClient()
	req, err := http.NewRequest(http.MethodHead, targetURL, nil)
	if err == nil {
		req.Header.Set("User-Agent", faviconUserAgent)
		if resp, doErr := client.Do(req); doErr == nil {
			_ = resp.Body.Close()
			if resp.StatusCode >= 200 && resp.StatusCode < 300 {
				return resp.ContentLength != 0
			}
			// 部分站点禁用 HEAD（405/403），尝试小范围 GET 探活
			if resp.StatusCode != http.StatusMethodNotAllowed && resp.StatusCode != http.StatusForbidden {
				return false
			}
		}
	}

	reqGet, err := http.NewRequest(http.MethodGet, targetURL, nil)
	if err != nil {
		return false
	}
	reqGet.Header.Set("User-Agent", faviconUserAgent)
	reqGet.Header.Set("Range", "bytes=0-31")
	respGet, err := client.Do(reqGet)
	if err != nil {
		return false
	}
	defer respGet.Body.Close()
	if respGet.StatusCode != http.StatusOK && respGet.StatusCode != http.StatusPartialContent {
		return false
	}
	buf, _ := io.ReadAll(io.LimitReader(respGet.Body, 32))
	return len(buf) > 0
}

func GetOneFaviconURL(urlStr string) (string, error) {
	_, iconURL := FetchPageMeta(urlStr)
	if iconURL == "" {
		return "", fmt.Errorf("not found ico")
	}
	return iconURL, nil
}

// 获取远程文件的大小
func GetRemoteFileSize(targetURL string) (int64, error) {
	if _, err := ValidateTargetURL(targetURL); err != nil {
		return 0, err
	}
	client := SafeHTTPClient()
	req, err := http.NewRequest(http.MethodHead, targetURL, nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set("User-Agent", faviconUserAgent)

	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return 0, fmt.Errorf("HTTP request failed, status code: %d", resp.StatusCode)
	}
	return resp.ContentLength, nil
}

func normalizeSVGCheckValue(v string) string {
	var b strings.Builder
	b.Grow(len(v))
	for _, r := range v {
		if r <= 0x20 || r == 0x7f {
			continue
		}
		if r >= 'A' && r <= 'Z' {
			r += 'a' - 'A'
		}
		b.WriteRune(r)
	}
	return b.String()
}

func hasUnsafeSVGCSSURL(v string) bool {
	matches := reCSSURL.FindAllStringSubmatch(v, -1)
	for _, m := range matches {
		if len(m) < 2 {
			continue
		}
		target := strings.TrimSpace(m[1])
		if target == "" {
			continue
		}
		if !strings.HasPrefix(target, "#") {
			return true
		}
	}
	return false
}

var errUnsafeSVGContent = errors.New("unsafe svg content")

// ValidateSafeSVGXML 使用 encoding/xml 对 SVG 执行严格词法与结构安全校验（自动解码 XML 实体并检查完整闭合），
// 抵御 XML 命名空间标签变形、字符实体混淆、<!DOCTYPE>/<!ENTITY>、外部资源引用及脚本/事件属性注入。
func ValidateSafeSVGXML(raw []byte) error {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return errUnsafeSVGContent
	}
	dec := xml.NewDecoder(bytes.NewReader(trimmed))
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
			return errUnsafeSVGContent
		case xml.ProcInst:
			if !strings.EqualFold(strings.TrimSpace(t.Target), "xml") {
				return errUnsafeSVGContent
			}
		case xml.StartElement:
			tag := strings.ToLower(strings.TrimSpace(t.Name.Local))
			if depth == 0 {
				rootCount++
				if rootCount != 1 || tag != "svg" {
					return errUnsafeSVGContent
				}
			}
			depth++

			switch tag {
			case "script", "foreignobject", "iframe", "object", "embed", "applet", "meta", "link", "base", "form", "input", "audio", "video", "a", "set", "animate", "animatetransform", "animatemotion", "handler":
				return errUnsafeSVGContent
			case "style":
				inStyle = true
			}

			for _, attr := range t.Attr {
				attrName := strings.ToLower(strings.TrimSpace(attr.Name.Local))
				if strings.HasPrefix(attrName, "on") {
					return errUnsafeSVGContent
				}
				normVal := normalizeSVGCheckValue(attr.Value)
				if strings.Contains(normVal, "javascript:") ||
					strings.Contains(normVal, "vbscript:") ||
					strings.Contains(normVal, "data:text/html") ||
					strings.Contains(normVal, "data:image/svg") ||
					strings.Contains(normVal, "expression(") {
					return errUnsafeSVGContent
				}
				if attrName == "href" || attrName == "src" || attrName == "from" || attrName == "to" || attrName == "values" {
					trimmedAttr := strings.TrimSpace(attr.Value)
					if (attrName == "href" || attrName == "src") && trimmedAttr != "" && !strings.HasPrefix(trimmedAttr, "#") {
						return errUnsafeSVGContent
					}
				}
				if attrName == "style" && strings.Contains(normVal, "@import") {
					return errUnsafeSVGContent
				}
				if hasUnsafeSVGCSSURL(attr.Value) {
					return errUnsafeSVGContent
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
					return errUnsafeSVGContent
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
					hasUnsafeSVGCSSURL(text) {
					return errUnsafeSVGContent
				}
			}
		}
	}

	if rootCount != 1 || depth != 0 {
		return errUnsafeSVGContent
	}
	return nil
}

// IsSafeSVGContent 检查字节序列是否为合法且不含脚本/事件处理器的安全 SVG（基于严格 XML 解析）
func IsSafeSVGContent(data []byte) bool {
	return ValidateSafeSVGXML(data) == nil && !reDangerousSVG.Match(data)
}

// DetectImageExt 基于真实字节魔数/安全 SVG 检测图片扩展名
func DetectImageExt(data []byte) (string, error) {
	return detectImageExt(data)
}

func detectImageExt(data []byte) (string, error) {
	sniff := strings.ToLower(http.DetectContentType(data))
	switch {
	case strings.HasPrefix(sniff, "image/png"):
		return ".png", nil
	case strings.HasPrefix(sniff, "image/jpeg"):
		return ".jpg", nil
	case strings.HasPrefix(sniff, "image/gif"):
		return ".gif", nil
	case strings.HasPrefix(sniff, "image/webp"):
		return ".webp", nil
	case len(data) >= 4 && data[0] == 0x00 && data[1] == 0x00 && data[2] == 0x01 && data[3] == 0x00:
		return ".ico", nil
	}

	if IsSafeSVGContent(data) {
		return ".svg", nil
	}

	return "", errors.New("downloaded content is not a valid safe image")
}

func randomHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return strconv.FormatInt(time.Now().UnixNano(), 16)
	}
	return hex.EncodeToString(b)
}

// DownloadImage 下载远程图标并强制验证真实图像魔数与字节上限，返回落盘文件路径
func DownloadImage(targetURL, savePath string, maxSize int64) (string, error) {
	if _, err := ValidateTargetURL(targetURL); err != nil {
		return "", err
	}
	if maxSize <= 0 {
		maxSize = 1024 * 1024
	}

	client := SafeHTTPClient()
	req, err := http.NewRequest(http.MethodGet, targetURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", faviconUserAgent)
	req.Header.Set("Accept", "image/*,*/*;q=0.8")

	response, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()

	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return "", fmt.Errorf("HTTP request failed, status code: %d", response.StatusCode)
	}
	if response.ContentLength > maxSize {
		return "", fmt.Errorf("文件太大，不下载。大小：%d字节", response.ContentLength)
	}

	data, err := io.ReadAll(io.LimitReader(response.Body, maxSize+1))
	if err != nil {
		return "", err
	}
	if int64(len(data)) > maxSize {
		return "", fmt.Errorf("文件太大，不下载。超过限制：%d字节", maxSize)
	}
	if len(data) == 0 {
		return "", errors.New("empty image body")
	}

	fileExt, err := detectImageExt(data)
	if err != nil {
		return "", err
	}

	fileName := randomHex(16) + fileExt
	cleanSaveDir := strings.TrimRight(savePath, "/")
	destination := cleanSaveDir + "/" + fileName
	if err := os.MkdirAll(filepath.Dir(destination), 0755); err != nil {
		return "", err
	}

	if err := os.WriteFile(destination, data, 0644); err != nil {
		return "", err
	}
	return destination, nil
}

func GetOneFaviconURLAndUpload(urlStr string) (string, bool) {
	u, err := GetOneFaviconURL(urlStr)
	if err != nil {
		return "", false
	}
	return u, true
}
