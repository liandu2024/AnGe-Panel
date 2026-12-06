package system

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sun-panel/api/api_v1/common/apiReturn"
	"sun-panel/global"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

const (
	defaultExtensionReleasesAPIURL = "https://api.github.com/repos/" + defaultUpdateRepo + "/releases?per_page=50"
	defaultExtensionDownloadURL    = "https://github.com/" + defaultUpdateRepo + "/releases/latest/download/ange-panel-extension.zip"
	defaultExtensionReleasesPage   = "https://github.com/" + defaultUpdateRepo + "/releases"
	extensionReleaseCacheTTL       = 3 * time.Minute
	maxExtensionReleasesJSONBytes  = 2 * 1024 * 1024
)

// ExtensionReleaseInfo 返回给「系统设置 / 浏览器插件」的动态最新版下载信息。
type ExtensionReleaseInfo struct {
	TagName     string `json:"tagName"`
	Version     string `json:"version"`
	AssetName   string `json:"assetName"`
	AssetSize   int64  `json:"assetSize"`
	DownloadUrl string `json:"downloadUrl"`
	ReleaseUrl  string `json:"releaseUrl"`
	PublishedAt string `json:"publishedAt"`
	Source      string `json:"source"`
}

type extensionReleaseCacheEntry struct {
	info      ExtensionReleaseInfo
	expiresAt time.Time
}

var (
	extensionReleaseCacheMu sync.RWMutex
	extensionReleaseCache   *extensionReleaseCacheEntry
)

func fallbackExtensionReleaseInfo() ExtensionReleaseInfo {
	return ExtensionReleaseInfo{
		AssetName:   "ange-panel-extension.zip",
		DownloadUrl: defaultExtensionDownloadURL,
		ReleaseUrl:  defaultExtensionReleasesPage,
		Source:      "fallback",
	}
}

func isTrustedGitHubExtensionURL(raw string) bool {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme != "https" {
		return false
	}
	host := strings.ToLower(u.Hostname())
	return host == "github.com" || host == "objects.githubusercontent.com" || strings.HasSuffix(host, ".githubusercontent.com")
}

func isExtensionZipAssetName(name string) bool {
	lower := strings.ToLower(strings.TrimSpace(name))
	return strings.HasPrefix(lower, "ange-panel-extension") && strings.HasSuffix(lower, ".zip")
}

func extractExtensionVersionLabel(tagName, assetName string) string {
	tag := strings.TrimSpace(tagName)
	lowerTag := strings.ToLower(tag)
	for _, prefix := range []string{"ext-v", "extension-v", "ext-", "extension-"} {
		if strings.HasPrefix(lowerTag, prefix) {
			return strings.TrimSpace(tag[len(prefix):])
		}
	}
	lowerAsset := strings.ToLower(strings.TrimSpace(assetName))
	if strings.HasPrefix(lowerAsset, "ange-panel-extension-v") && strings.HasSuffix(lowerAsset, ".zip") {
		return strings.TrimSuffix(assetName[len("ange-panel-extension-v"):], ".zip")
	}
	if strings.HasPrefix(lowerAsset, "ange-panel-extension_") && strings.HasSuffix(lowerAsset, ".zip") {
		return strings.TrimSuffix(assetName[len("ange-panel-extension_"):], ".zip")
	}
	return normalizeVersionString(tag)
}

func isDedicatedExtensionTag(tagName string) bool {
	lower := strings.ToLower(strings.TrimSpace(tagName))
	for _, prefix := range []string{"ext-v", "extension-v", "ext-", "extension-"} {
		if strings.HasPrefix(lower, prefix) {
			return true
		}
	}
	return false
}

func parseReleaseTimestamp(publishedAt, createdAt string) time.Time {
	for _, raw := range []string{publishedAt, createdAt} {
		s := strings.TrimSpace(raw)
		if s == "" {
			continue
		}
		if ts, err := time.Parse(time.RFC3339, s); err == nil {
			return ts
		}
	}
	return time.Time{}
}

func pickLatestExtensionRelease(releases []githubReleasePayload) (ExtensionReleaseInfo, bool) {
	var (
		hasExt      bool
		bestExt     ExtensionReleaseInfo
		bestExtTime time.Time

		hasPanel      bool
		bestPanel     ExtensionReleaseInfo
		bestPanelTime time.Time
	)

	for _, rel := range releases {
		if rel.Draft {
			continue
		}
		var chosen *githubReleaseAsset
		for i := range rel.Assets {
			asset := &rel.Assets[i]
			if !isExtensionZipAssetName(asset.Name) {
				continue
			}
			if !isTrustedGitHubExtensionURL(asset.BrowserDownloadURL) {
				continue
			}
			// 优先选择标准固定文件名 ange-panel-extension.zip
			if strings.EqualFold(strings.TrimSpace(asset.Name), "ange-panel-extension.zip") {
				chosen = asset
				break
			}
			if chosen == nil {
				chosen = asset
			}
		}
		if chosen == nil {
			continue
		}
		releaseURL := strings.TrimSpace(rel.HTMLURL)
		if !isTrustedGitHubExtensionURL(releaseURL) {
			releaseURL = defaultExtensionReleasesPage
		}
		cand := ExtensionReleaseInfo{
			TagName:     strings.TrimSpace(rel.TagName),
			Version:     extractExtensionVersionLabel(rel.TagName, chosen.Name),
			AssetName:   strings.TrimSpace(chosen.Name),
			AssetSize:   chosen.Size,
			DownloadUrl: strings.TrimSpace(chosen.BrowserDownloadURL),
			ReleaseUrl:  releaseURL,
			PublishedAt: strings.TrimSpace(rel.PublishedAt),
			Source:      "github_api",
		}
		candTime := parseReleaseTimestamp(rel.PublishedAt, rel.CreatedAt)

		// GitHub Releases API 会将 make_latest=false 的独立扩展发布（ext-v*）排在主程序发布之后，
		// 因此不能直接取列表首项：存在独立扩展发布时始终优先在 ext-v* 中按版本号/发布时间取最新，
		// 仅在无独立扩展发布时回退到最新的主程序附带扩展发布。
		if isDedicatedExtensionTag(cand.TagName) {
			if !hasExt {
				hasExt = true
				bestExt = cand
				bestExtTime = candTime
				continue
			}
			cmp := compareVersions(cand.Version, bestExt.Version)
			if cmp > 0 || (cmp == 0 && candTime.After(bestExtTime)) {
				bestExt = cand
				bestExtTime = candTime
			}
			continue
		}

		if !hasPanel {
			hasPanel = true
			bestPanel = cand
			bestPanelTime = candTime
			continue
		}
		if !candTime.IsZero() || !bestPanelTime.IsZero() {
			if candTime.After(bestPanelTime) {
				bestPanel = cand
				bestPanelTime = candTime
			}
		} else if compareVersions(cand.Version, bestPanel.Version) > 0 {
			bestPanel = cand
		}
	}

	if hasExt {
		return bestExt, true
	}
	if hasPanel {
		return bestPanel, true
	}
	return ExtensionReleaseInfo{}, false
}

func resolveLatestExtensionRelease(ctx context.Context, client *http.Client, releasesAPIURL string) (ExtensionReleaseInfo, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, releasesAPIURL, nil)
	if err != nil {
		return fallbackExtensionReleaseInfo(), err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "AnGe-Panel-Extension-Resolver")

	resp, err := client.Do(req)
	if err != nil {
		return fallbackExtensionReleaseInfo(), err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fallbackExtensionReleaseInfo(), fmt.Errorf("github releases status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxExtensionReleasesJSONBytes))
	if err != nil {
		return fallbackExtensionReleaseInfo(), err
	}

	var releases []githubReleasePayload
	if err := json.Unmarshal(body, &releases); err != nil {
		return fallbackExtensionReleaseInfo(), err
	}

	if info, ok := pickLatestExtensionRelease(releases); ok {
		return info, nil
	}
	return fallbackExtensionReleaseInfo(), fmt.Errorf("no extension zip asset found in recent releases")
}

// GetExtensionRelease 动态解析 GitHub 上最新包含浏览器插件安装包的 Release 下载地址。
// 同时兼容主程序发版（v*）与独立插件发版（ext-v*），遇 API 限流或网络异常时优雅降级为 GitHub 最新直链。
func (a About) GetExtensionRelease(c *gin.Context) {
	now := time.Now()
	extensionReleaseCacheMu.RLock()
	if extensionReleaseCache != nil && now.Before(extensionReleaseCache.expiresAt) {
		cached := extensionReleaseCache.info
		extensionReleaseCacheMu.RUnlock()
		apiReturn.SuccessData(c, cached)
		return
	}
	extensionReleaseCacheMu.RUnlock()

	apiURL := strings.TrimSpace(os.Getenv("ANGE_EXTENSION_RELEASES_URL"))
	if apiURL == "" {
		apiURL = defaultExtensionReleasesAPIURL
	}

	client := &http.Client{Timeout: 8 * time.Second}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 8*time.Second)
	defer cancel()

	info, err := resolveLatestExtensionRelease(ctx, client, apiURL)
	if err != nil {
		if global.Logger != nil {
			global.Logger.Warnf("GetExtensionRelease fallback: %v", err)
		}
		apiReturn.SuccessData(c, info)
		return
	}

	extensionReleaseCacheMu.Lock()
	extensionReleaseCache = &extensionReleaseCacheEntry{
		info:      info,
		expiresAt: time.Now().Add(extensionReleaseCacheTTL),
	}
	extensionReleaseCacheMu.Unlock()

	apiReturn.SuccessData(c, info)
}
