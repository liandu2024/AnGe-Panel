package system

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sun-panel/api/api_v1/common/apiReturn"
	"sun-panel/global"
	"sun-panel/lib/cmn"
	"sync/atomic"
	"time"

	"github.com/gin-gonic/gin"
)

const (
	defaultUpdateRepo       = "liandu2024/AnGe-Panel"
	defaultUpdateAPIURL     = "https://api.github.com/repos/" + defaultUpdateRepo + "/releases/latest"
	defaultUpdateWebLatest  = "https://github.com/" + defaultUpdateRepo + "/releases/latest"
	defaultUpdateRawBase    = "https://raw.githubusercontent.com/" + defaultUpdateRepo
	defaultReleasePageBase  = "https://github.com/" + defaultUpdateRepo + "/releases/tag/"
	defaultDownloadBase     = "https://github.com/" + defaultUpdateRepo + "/releases/download/"
	maxUpdateChecksumsBytes = 1 * 1024 * 1024
	maxUpdateArchiveBytes   = 100 * 1024 * 1024
	maxUpdateBinaryBytes    = 80 * 1024 * 1024
)

var (
	updateApplyRunning atomic.Bool
	defaultUpdateDeps  = newDefaultUpdateDeps()
)

type githubReleaseAsset struct {
	Name               string `json:"name"`
	Size               int64  `json:"size"`
	BrowserDownloadURL string `json:"browser_download_url"`
}

type githubReleasePayload struct {
	TagName     string               `json:"tag_name"`
	Name        string               `json:"name"`
	Body        string               `json:"body"`
	HTMLURL     string               `json:"html_url"`
	CreatedAt   string               `json:"created_at"`
	PublishedAt string               `json:"published_at"`
	Draft       bool                 `json:"draft"`
	Prerelease  bool                 `json:"prerelease"`
	Assets      []githubReleaseAsset `json:"assets"`
}

// UpdateCheckResult 为前端「关于 -> 检查更新」弹窗返回的统一结构。
type UpdateCheckResult struct {
	CurrentVersion string `json:"currentVersion"`
	LatestVersion  string `json:"latestVersion"`
	HasUpdate      bool   `json:"hasUpdate"`
	CanSelfUpdate  bool   `json:"canSelfUpdate"`
	RuntimeEnv     string `json:"runtimeEnv"`
	ReleaseNotes   string `json:"releaseNotes"`
	ReleaseUrl     string `json:"releaseUrl"`
	PublishedAt    string `json:"publishedAt"`
	AssetName      string `json:"assetName"`
	AssetSize      int64  `json:"assetSize"`
}

type resolvedReleaseInfo struct {
	Result         UpdateCheckResult
	TagName        string
	AssetURL       string
	ChecksumsURL   string
	AllowedExtraIP string
}

type updateDeps struct {
	currentVersion func() string
	runtimeEnv     func() string
	goArch         func() string
	apiURL         func() string
	webLatestURL   func() string
	rawBaseURL     func() string
	httpClient     func(timeout time.Duration, extraAllowedHost string) *http.Client
	executablePath func() (string, error)
	verifyBinary   func(ctx context.Context, binPath string) error
	triggerRestart func(exePath string)
	restartDelay   time.Duration
}

func newDefaultUpdateDeps() updateDeps {
	return updateDeps{
		currentVersion: func() string {
			return strings.TrimSpace(cmn.GetSysVersionInfo().Version)
		},
		runtimeEnv: detectRuntimeEnv,
		goArch: func() string {
			return runtime.GOARCH
		},
		apiURL: func() string {
			if v := strings.TrimSpace(os.Getenv("ANGE_UPDATE_API_URL")); v != "" {
				return v
			}
			return defaultUpdateAPIURL
		},
		webLatestURL: func() string {
			return defaultUpdateWebLatest
		},
		rawBaseURL: func() string {
			return defaultUpdateRawBase
		},
		httpClient: buildSafeUpdateHTTPClient,
		executablePath: func() (string, error) {
			exe, err := os.Executable()
			if err != nil {
				return "", err
			}
			if resolved, evalErr := filepath.EvalSymlinks(exe); evalErr == nil && resolved != "" {
				return resolved, nil
			}
			return exe, nil
		},
		verifyBinary: verifyExtractedBinary,
		triggerRestart: func(exePath string) {
			if !global.RequestSelfRestart(exePath) {
				if global.Logger != nil {
					global.Logger.Warn("Self-restart channel already busy; exiting with code 1 for supervisor respawn")
				}
				os.Exit(1)
			}
		},
		restartDelay: 450 * time.Millisecond,
	}
}

func releaseArchLabel(goarch string) string {
	switch strings.ToLower(strings.TrimSpace(goarch)) {
	case "amd64":
		return "amd64"
	case "arm64":
		return "arm64"
	case "arm":
		return "armv7"
	case "386":
		return "386"
	case "riscv64":
		return "riscv64"
	default:
		return ""
	}
}

// canSelfUpdateFor 仅允许原生 Linux 与 OpenWrt 且存在官方静态构建包的架构启用站内自动更新。
func canSelfUpdateFor(runtimeEnv, goarch string) bool {
	switch strings.ToLower(strings.TrimSpace(runtimeEnv)) {
	case "linux", "openwrt":
		return releaseArchLabel(goarch) != ""
	default:
		return false
	}
}

func normalizeVersionString(raw string) string {
	s := strings.TrimSpace(raw)
	s = strings.TrimPrefix(s, "v")
	s = strings.TrimPrefix(s, "V")
	if idx := strings.IndexAny(s, "-+"); idx > 0 {
		s = s[:idx]
	}
	return strings.TrimSpace(s)
}

func parseVersionParts(raw string) []int {
	norm := normalizeVersionString(raw)
	if norm == "" {
		return nil
	}
	segments := strings.Split(norm, ".")
	parts := make([]int, 0, len(segments))
	for _, seg := range segments {
		seg = strings.TrimSpace(seg)
		if seg == "" {
			parts = append(parts, 0)
			continue
		}
		// 提取前导数字（兼容 2.26rc1 等写法）
		end := 0
		for end < len(seg) && seg[end] >= '0' && seg[end] <= '9' {
			end++
		}
		if end == 0 {
			parts = append(parts, 0)
			continue
		}
		n, err := strconv.Atoi(seg[:end])
		if err != nil {
			n = 0
		}
		parts = append(parts, n)
	}
	return parts
}

// compareVersions 比较两个版本号：a < b 返回 -1，a == b 返回 0，a > b 返回 1。
func compareVersions(a, b string) int {
	pa := parseVersionParts(a)
	pb := parseVersionParts(b)
	maxLen := len(pa)
	if len(pb) > maxLen {
		maxLen = len(pb)
	}
	for i := 0; i < maxLen; i++ {
		va, vb := 0, 0
		if i < len(pa) {
			va = pa[i]
		}
		if i < len(pb) {
			vb = pb[i]
		}
		if va < vb {
			return -1
		}
		if va > vb {
			return 1
		}
	}
	return 0
}

func isAllowedUpdateURL(rawURL, extraAllowedHost string) bool {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || u.Host == "" {
		return false
	}
	host := strings.ToLower(u.Hostname())
	extraHost := strings.ToLower(strings.TrimSpace(extraAllowedHost))

	// 测试或企业镜像通过 ANGE_UPDATE_API_URL 显式指定的同源 Host 放行（允许 http 本地环回测试）
	if extraHost != "" && host == extraHost {
		return u.Scheme == "https" || u.Scheme == "http"
	}

	if u.Scheme != "https" {
		return false
	}
	switch host {
	case "api.github.com",
		"github.com",
		"raw.githubusercontent.com",
		"objects.githubusercontent.com",
		"release-assets.githubusercontent.com",
		"github-releases.githubusercontent.com":
		return true
	default:
		return strings.HasSuffix(host, ".githubusercontent.com")
	}
}

func buildSafeUpdateHTTPClient(timeout time.Duration, extraAllowedHost string) *http.Client {
	return &http.Client{
		Timeout: timeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 6 {
				return errors.New("too many redirects")
			}
			if !isAllowedUpdateURL(req.URL.String(), extraAllowedHost) {
				return fmt.Errorf("blocked redirect to untrusted host: %s", req.URL.Hostname())
			}
			return nil
		},
	}
}

func extractExtraAllowedHost(apiURL string) string {
	if strings.EqualFold(strings.TrimSpace(apiURL), defaultUpdateAPIURL) {
		return ""
	}
	u, err := url.Parse(strings.TrimSpace(apiURL))
	if err != nil {
		return ""
	}
	return strings.ToLower(u.Hostname())
}

func extractChangelogSection(markdown, version string) string {
	norm := normalizeVersionString(version)
	if norm == "" || strings.TrimSpace(markdown) == "" {
		return ""
	}
	heading := "## v" + norm
	lines := strings.Split(strings.ReplaceAll(markdown, "\r\n", "\n"), "\n")
	var out []string
	found := false
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if !found {
			if trimmed == heading {
				found = true
			}
			continue
		}
		if strings.HasPrefix(trimmed, "## v") {
			break
		}
		out = append(out, line)
	}
	return strings.TrimSpace(strings.Join(out, "\n"))
}

func fetchLatestReleaseFallback(ctx context.Context, deps updateDeps, currentVer string) (*githubReleasePayload, error) {
	noRedirectClient := &http.Client{
		Timeout: 15 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, deps.webLatestURL(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "AnGe-Panel/"+currentVer)
	resp, err := noRedirectClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	loc := strings.TrimSpace(resp.Header.Get("Location"))
	if loc == "" {
		return nil, fmt.Errorf("fallback latest release redirect missing (HTTP %d)", resp.StatusCode)
	}
	tag := strings.TrimSpace(path.Base(strings.TrimRight(loc, "/")))
	norm := normalizeVersionString(tag)
	if norm == "" {
		return nil, fmt.Errorf("invalid release tag from redirect: %q", loc)
	}
	if !strings.HasPrefix(tag, "v") && !strings.HasPrefix(tag, "V") {
		tag = "v" + norm
	}

	notes := ""
	rawURL := strings.TrimRight(deps.rawBaseURL(), "/") + "/" + tag + "/UPDATELOG.md"
	if isAllowedUpdateURL(rawURL, "") {
		client := deps.httpClient(10*time.Second, "")
		if noteReq, rErr := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil); rErr == nil {
			noteReq.Header.Set("User-Agent", "AnGe-Panel/"+currentVer)
			if noteResp, dErr := client.Do(noteReq); dErr == nil {
				defer noteResp.Body.Close()
				if noteResp.StatusCode == http.StatusOK {
					if rawBytes, readErr := io.ReadAll(io.LimitReader(noteResp.Body, maxUpdateChecksumsBytes)); readErr == nil {
						notes = extractChangelogSection(string(rawBytes), norm)
					}
				}
			}
		}
	}

	arch := releaseArchLabel(deps.goArch())
	var assets []githubReleaseAsset
	if arch != "" {
		assetName := fmt.Sprintf("ange-panel_%s_linux_%s.tar.gz", norm, arch)
		assets = append(assets,
			githubReleaseAsset{
				Name:               assetName,
				BrowserDownloadURL: defaultDownloadBase + tag + "/" + assetName,
			},
			githubReleaseAsset{
				Name:               "SHA256SUMS.txt",
				BrowserDownloadURL: defaultDownloadBase + tag + "/SHA256SUMS.txt",
			},
		)
	}

	return &githubReleasePayload{
		TagName: tag,
		Name:    tag,
		Body:    notes,
		HTMLURL: defaultReleasePageBase + tag,
		Assets:  assets,
	}, nil
}

func resolveLatestRelease(ctx context.Context, deps updateDeps) (*resolvedReleaseInfo, error) {
	currentVer := normalizeVersionString(deps.currentVersion())
	if currentVer == "" {
		currentVer = "0.0"
	}
	env := deps.runtimeEnv()
	goarch := deps.goArch()
	apiURL := strings.TrimSpace(deps.apiURL())
	extraHost := extractExtraAllowedHost(apiURL)

	if !isAllowedUpdateURL(apiURL, extraHost) {
		return nil, fmt.Errorf("untrusted update API URL: %s", apiURL)
	}

	var payload *githubReleasePayload
	client := deps.httpClient(15*time.Second, extraHost)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "AnGe-Panel/"+currentVer)

	resp, err := client.Do(req)
	if err != nil {
		if extraHost == "" {
			if fb, fbErr := fetchLatestReleaseFallback(ctx, deps, currentVer); fbErr == nil {
				payload = fb
			} else {
				return nil, fmt.Errorf("request latest release failed: %w", err)
			}
		} else {
			return nil, fmt.Errorf("request latest release failed: %w", err)
		}
	} else {
		defer resp.Body.Close()
		if resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusTooManyRequests {
			// GitHub API 匿名速率限制时自动走 releases/latest 302 回退
			if extraHost == "" {
				fb, fbErr := fetchLatestReleaseFallback(ctx, deps, currentVer)
				if fbErr != nil {
					return nil, fmt.Errorf("GitHub API rate limited (HTTP %d), fallback failed: %w", resp.StatusCode, fbErr)
				}
				payload = fb
			} else {
				return nil, fmt.Errorf("update API returned HTTP %d", resp.StatusCode)
			}
		} else if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("update API returned HTTP %d", resp.StatusCode)
		} else {
			bodyBytes, readErr := io.ReadAll(io.LimitReader(resp.Body, 2*1024*1024))
			if readErr != nil {
				return nil, fmt.Errorf("read update API response failed: %w", readErr)
			}
			var decoded githubReleasePayload
			if jsonErr := json.Unmarshal(bodyBytes, &decoded); jsonErr != nil {
				return nil, fmt.Errorf("parse update API response failed: %w", jsonErr)
			}
			if decoded.Draft || decoded.Prerelease {
				return nil, errors.New("latest release is a draft or prerelease")
			}
			payload = &decoded
		}
	}

	latestVer := normalizeVersionString(payload.TagName)
	if latestVer == "" {
		latestVer = normalizeVersionString(payload.Name)
	}
	if latestVer == "" {
		return nil, errors.New("latest release version is empty")
	}

	tagName := strings.TrimSpace(payload.TagName)
	if tagName == "" {
		tagName = "v" + latestVer
	}
	releaseURL := strings.TrimSpace(payload.HTMLURL)
	if releaseURL == "" {
		releaseURL = defaultReleasePageBase + tagName
	}

	arch := releaseArchLabel(goarch)
	wantAsset := ""
	if arch != "" {
		wantAsset = fmt.Sprintf("ange-panel_%s_linux_%s.tar.gz", latestVer, arch)
	}

	var (
		assetName    string
		assetSize    int64
		assetURL     string
		checksumsURL string
	)
	for _, a := range payload.Assets {
		name := strings.TrimSpace(a.Name)
		if wantAsset != "" && name == wantAsset {
			assetName = name
			assetSize = a.Size
			assetURL = strings.TrimSpace(a.BrowserDownloadURL)
		}
		if name == "SHA256SUMS.txt" {
			checksumsURL = strings.TrimSpace(a.BrowserDownloadURL)
		}
	}

	hasUpdate := compareVersions(currentVer, latestVer) < 0
	canSelf := canSelfUpdateFor(env, goarch) && assetURL != "" && checksumsURL != ""

	return &resolvedReleaseInfo{
		Result: UpdateCheckResult{
			CurrentVersion: currentVer,
			LatestVersion:  latestVer,
			HasUpdate:      hasUpdate,
			CanSelfUpdate:  canSelf,
			RuntimeEnv:     env,
			ReleaseNotes:   strings.TrimSpace(payload.Body),
			ReleaseUrl:     releaseURL,
			PublishedAt:    strings.TrimSpace(payload.PublishedAt),
			AssetName:      assetName,
			AssetSize:      assetSize,
		},
		TagName:        tagName,
		AssetURL:       assetURL,
		ChecksumsURL:   checksumsURL,
		AllowedExtraIP: extraHost,
	}, nil
}

func parseSHA256Sums(content, targetFile string) (string, error) {
	want := strings.TrimSpace(targetFile)
	if want == "" {
		return "", errors.New("target filename is empty")
	}
	for _, rawLine := range strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		sum := strings.ToLower(strings.TrimSpace(fields[0]))
		name := strings.TrimPrefix(strings.TrimSpace(fields[1]), "*")
		name = strings.TrimPrefix(name, "./")
		if path.Base(name) == want || name == want {
			if len(sum) != 64 {
				return "", fmt.Errorf("invalid sha256 length for %s", want)
			}
			if _, err := hex.DecodeString(sum); err != nil {
				return "", fmt.Errorf("invalid sha256 hex for %s: %w", want, err)
			}
			return sum, nil
		}
	}
	return "", fmt.Errorf("checksum entry not found for %s", want)
}

func downloadChecksums(ctx context.Context, client *http.Client, rawURL, extraHost, currentVer string) (string, error) {
	if !isAllowedUpdateURL(rawURL, extraHost) {
		return "", fmt.Errorf("untrusted checksum URL: %s", rawURL)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "AnGe-Panel/"+currentVer)
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("download SHA256SUMS.txt failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("download SHA256SUMS.txt returned HTTP %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxUpdateChecksumsBytes+1))
	if err != nil {
		return "", err
	}
	if int64(len(data)) > maxUpdateChecksumsBytes {
		return "", errors.New("SHA256SUMS.txt exceeds size limit")
	}
	return string(data), nil
}

func downloadArchiveAndVerify(ctx context.Context, client *http.Client, rawURL, extraHost, currentVer, expectedSHA256 string) (string, error) {
	if !isAllowedUpdateURL(rawURL, extraHost) {
		return "", fmt.Errorf("untrusted archive URL: %s", rawURL)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "AnGe-Panel/"+currentVer)
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("download update package failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("download update package returned HTTP %d", resp.StatusCode)
	}

	tmpFile, err := os.CreateTemp("", "ange-panel-update-*.tar.gz")
	if err != nil {
		return "", fmt.Errorf("create temp archive file failed: %w", err)
	}
	tmpPath := tmpFile.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()

	hasher := sha256.New()
	limited := io.LimitReader(resp.Body, maxUpdateArchiveBytes+1)
	written, copyErr := io.Copy(io.MultiWriter(tmpFile, hasher), limited)
	closeErr := tmpFile.Close()
	if copyErr != nil {
		return "", fmt.Errorf("write update archive failed: %w", copyErr)
	}
	if closeErr != nil {
		return "", fmt.Errorf("close update archive failed: %w", closeErr)
	}
	if written > maxUpdateArchiveBytes {
		return "", errors.New("update archive exceeds maximum allowed size")
	}

	actualSHA := hex.EncodeToString(hasher.Sum(nil))
	if !strings.EqualFold(actualSHA, strings.TrimSpace(expectedSHA256)) {
		return "", fmt.Errorf("SHA256 mismatch: expected %s, got %s", expectedSHA256, actualSHA)
	}

	cleanup = false
	return tmpPath, nil
}

func extractBinaryFromTarGz(archivePath, targetDir string) (string, error) {
	f, err := os.Open(archivePath)
	if err != nil {
		return "", err
	}
	defer f.Close()

	gzr, err := gzip.NewReader(f)
	if err != nil {
		return "", fmt.Errorf("invalid gzip archive: %w", err)
	}
	defer gzr.Close()

	tr := tar.NewReader(gzr)
	for {
		hdr, nextErr := tr.Next()
		if errors.Is(nextErr, io.EOF) {
			break
		}
		if nextErr != nil {
			return "", fmt.Errorf("read tar entry failed: %w", nextErr)
		}
		if hdr.Typeflag != tar.TypeReg && hdr.Typeflag != tar.TypeRegA {
			continue
		}
		cleanName := path.Clean(strings.ReplaceAll(hdr.Name, "\\", "/"))
		if strings.HasPrefix(cleanName, "/") || strings.HasPrefix(cleanName, "..") {
			continue
		}
		if path.Base(cleanName) != "ange-panel" {
			continue
		}
		if hdr.Size <= 0 || hdr.Size > maxUpdateBinaryBytes {
			return "", fmt.Errorf("unexpected binary size in archive: %d", hdr.Size)
		}

		outFile, createErr := os.CreateTemp(targetDir, ".ange-panel.new-*")
		if createErr != nil {
			return "", fmt.Errorf("create staged binary in %s failed: %w", targetDir, createErr)
		}
		outPath := outFile.Name()
		cleanup := true
		defer func() {
			if cleanup {
				_ = os.Remove(outPath)
			}
		}()

		written, copyErr := io.Copy(outFile, io.LimitReader(tr, maxUpdateBinaryBytes+1))
		if copyErr != nil {
			_ = outFile.Close()
			return "", fmt.Errorf("extract binary failed: %w", copyErr)
		}
		if written <= 0 || written > maxUpdateBinaryBytes {
			_ = outFile.Close()
			return "", errors.New("extracted binary size out of bounds")
		}
		if chmodErr := outFile.Chmod(0755); chmodErr != nil {
			_ = outFile.Close()
			return "", fmt.Errorf("chmod staged binary failed: %w", chmodErr)
		}
		if syncErr := outFile.Sync(); syncErr != nil {
			_ = outFile.Close()
			return "", fmt.Errorf("sync staged binary failed: %w", syncErr)
		}
		if closeErr := outFile.Close(); closeErr != nil {
			return "", fmt.Errorf("close staged binary failed: %w", closeErr)
		}
		cleanup = false
		return outPath, nil
	}

	return "", errors.New("binary 'ange-panel' not found in release archive")
}

func checkTargetDirWritable(dir string) error {
	probe, err := os.CreateTemp(dir, ".ange-panel-write-check-*")
	if err != nil {
		return err
	}
	name := probe.Name()
	_ = probe.Close()
	_ = os.Remove(name)
	return nil
}

func verifyExtractedBinary(ctx context.Context, binPath string) error {
	verifyCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(verifyCtx, binPath, "-version")
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("new binary self-check failed: %w (%s)", err, strings.TrimSpace(out.String()))
	}
	if !strings.Contains(out.String(), "AnGe-Panel") {
		return fmt.Errorf("unexpected -version output: %q", strings.TrimSpace(out.String()))
	}
	return nil
}

func isEnglishRequest(c *gin.Context) bool {
	lang := strings.ToLower(strings.TrimSpace(c.GetHeader("lang")))
	return strings.HasPrefix(lang, "en")
}

func localizedUpdateErr(c *gin.Context, zhMsg, enMsg string) string {
	if isEnglishRequest(c) {
		return enMsg
	}
	return zhMsg
}

// CheckUpdate 检查 GitHub 最新正式版本与当前版本差异及更新说明。
func (a *About) CheckUpdate(c *gin.Context) {
	a.checkUpdateWith(c, defaultUpdateDeps)
}

func (a *About) checkUpdateWith(c *gin.Context, deps updateDeps) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 20*time.Second)
	defer cancel()

	resolved, err := resolveLatestRelease(ctx, deps)
	if err != nil {
		if global.Logger != nil {
			global.Logger.Warnf("CheckUpdate failed: %v", err)
		}
		apiReturn.Error(c, localizedUpdateErr(
			c,
			"检查更新失败，无法获取最新版本信息，请稍后重试",
			"Failed to check for updates. Please verify network connectivity and try again.",
		))
		return
	}

	apiReturn.SuccessData(c, resolved.Result)
}

// ApplyUpdate 仅限管理员在原生 Linux / OpenWrt 环境下执行在线下载、SHA256 校验、原子替换并热重启。
func (a *About) ApplyUpdate(c *gin.Context) {
	a.applyUpdateWith(c, defaultUpdateDeps)
}

func (a *About) applyUpdateWith(c *gin.Context, deps updateDeps) {
	env := deps.runtimeEnv()
	goarch := deps.goArch()
	if !canSelfUpdateFor(env, goarch) {
		apiReturn.Error(c, localizedUpdateErr(
			c,
			"当前运行环境不支持在线自动更新（仅支持原生 Linux / OpenWrt 部署）",
			"In-place auto-update is only supported on native Linux and OpenWrt deployments.",
		))
		return
	}

	if !updateApplyRunning.CompareAndSwap(false, true) {
		apiReturn.Error(c, localizedUpdateErr(
			c,
			"更新任务正在进行中，请稍候",
			"An update is already in progress. Please wait.",
		))
		return
	}
	restarting := false
	defer func() {
		if !restarting {
			updateApplyRunning.Store(false)
		}
	}()

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Minute)
	defer cancel()

	resolved, err := resolveLatestRelease(ctx, deps)
	if err != nil {
		if global.Logger != nil {
			global.Logger.Warnf("ApplyUpdate resolve release failed: %v", err)
		}
		apiReturn.Error(c, localizedUpdateErr(
			c,
			"获取最新版本信息失败，请检查网络连接",
			"Failed to fetch latest release metadata. Please check network connectivity.",
		))
		return
	}

	if !resolved.Result.HasUpdate {
		apiReturn.Error(c, localizedUpdateErr(
			c,
			fmt.Sprintf("当前已是最新版本（v%s）", resolved.Result.CurrentVersion),
			fmt.Sprintf("Already up to date (v%s).", resolved.Result.CurrentVersion),
		))
		return
	}

	if resolved.AssetURL == "" || resolved.ChecksumsURL == "" || resolved.Result.AssetName == "" {
		apiReturn.Error(c, localizedUpdateErr(
			c,
			"未找到适用于当前架构的官方安装包或校验文件",
			"Official release package or checksums file not found for this architecture.",
		))
		return
	}

	targetExe, err := deps.executablePath()
	if err != nil || strings.TrimSpace(targetExe) == "" {
		apiReturn.Error(c, localizedUpdateErr(
			c,
			"无法定位当前运行程序路径",
			"Unable to determine current executable path.",
		))
		return
	}
	targetDir := filepath.Dir(targetExe)
	if err := checkTargetDirWritable(targetDir); err != nil {
		if global.Logger != nil {
			global.Logger.Warnf("ApplyUpdate target dir not writable (%s): %v", targetDir, err)
		}
		apiReturn.Error(c, localizedUpdateErr(
			c,
			fmt.Sprintf("当前进程对程序目录（%s）缺少写权限，请使用对应权限运行或通过安装脚本升级", targetDir),
			fmt.Sprintf("Executable directory (%s) is not writable by the current process.", targetDir),
		))
		return
	}

	downloadClient := deps.httpClient(4*time.Minute, resolved.AllowedExtraIP)
	checksumClient := deps.httpClient(20*time.Second, resolved.AllowedExtraIP)

	sumsText, err := downloadChecksums(ctx, checksumClient, resolved.ChecksumsURL, resolved.AllowedExtraIP, resolved.Result.CurrentVersion)
	if err != nil {
		if global.Logger != nil {
			global.Logger.Warnf("ApplyUpdate download checksums failed: %v", err)
		}
		apiReturn.Error(c, localizedUpdateErr(
			c,
			"下载校验文件失败，已中止更新",
			"Failed to download checksums file. Update aborted.",
		))
		return
	}
	expectedSHA, err := parseSHA256Sums(sumsText, resolved.Result.AssetName)
	if err != nil {
		if global.Logger != nil {
			global.Logger.Warnf("ApplyUpdate parse checksum failed: %v", err)
		}
		apiReturn.Error(c, localizedUpdateErr(
			c,
			"安装包校验信息缺失或格式异常，已中止更新",
			"Missing or invalid checksum entry for target package. Update aborted.",
		))
		return
	}

	archivePath, err := downloadArchiveAndVerify(ctx, downloadClient, resolved.AssetURL, resolved.AllowedExtraIP, resolved.Result.CurrentVersion, expectedSHA)
	if err != nil {
		if global.Logger != nil {
			global.Logger.Warnf("ApplyUpdate download/verify failed: %v", err)
		}
		apiReturn.Error(c, localizedUpdateErr(
			c,
			"下载更新包或 SHA256 校验失败，已中止更新",
			"Failed to download update package or verify SHA256 checksum.",
		))
		return
	}
	defer os.Remove(archivePath)

	stagedBin, err := extractBinaryFromTarGz(archivePath, targetDir)
	if err != nil {
		if global.Logger != nil {
			global.Logger.Warnf("ApplyUpdate extract failed: %v", err)
		}
		apiReturn.Error(c, localizedUpdateErr(
			c,
			"解压更新包失败，请检查磁盘剩余空间",
			"Failed to extract update package. Please check available disk space.",
		))
		return
	}
	// 解压完毕立刻删除临时压缩包，释放内存/空间
	_ = os.Remove(archivePath)

	if err := deps.verifyBinary(ctx, stagedBin); err != nil {
		_ = os.Remove(stagedBin)
		if global.Logger != nil {
			global.Logger.Warnf("ApplyUpdate binary self-check failed: %v", err)
		}
		apiReturn.Error(c, localizedUpdateErr(
			c,
			"新版本程序完整性自检未通过，已保留当前版本",
			"New binary self-check failed. Current version has been preserved.",
		))
		return
	}

	if err := os.Rename(stagedBin, targetExe); err != nil {
		_ = os.Remove(stagedBin)
		if global.Logger != nil {
			global.Logger.Warnf("ApplyUpdate rename %s -> %s failed: %v", stagedBin, targetExe, err)
		}
		apiReturn.Error(c, localizedUpdateErr(
			c,
			"替换程序文件失败，请检查权限或磁盘空间",
			"Failed to replace executable binary. Please check permissions or disk space.",
		))
		return
	}

	restarting = true
	if global.Logger != nil {
		global.Logger.Infof("Self-update applied: v%s -> v%s (%s), scheduling in-place restart", resolved.Result.CurrentVersion, resolved.Result.LatestVersion, targetExe)
	}

	apiReturn.SuccessData(c, gin.H{
		"currentVersion": resolved.Result.CurrentVersion,
		"targetVersion":  resolved.Result.LatestVersion,
		"restarting":     true,
	})

	delay := deps.restartDelay
	if delay <= 0 {
		delay = 450 * time.Millisecond
	}
	go func(exe string) {
		time.Sleep(delay)
		deps.triggerRestart(exe)
	}(targetExe)
}
