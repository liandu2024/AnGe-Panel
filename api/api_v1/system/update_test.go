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
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sun-panel/api/api_v1/middleware"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func buildTestTarGz(t *testing.T, files map[string][]byte) ([]byte, string) {
	t.Helper()
	var buf bytes.Buffer
	gzw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gzw)
	for name, content := range files {
		hdr := &tar.Header{
			Name: name,
			Mode: 0755,
			Size: int64(len(content)),
		}
		if err := tw.WriteHeader(hdr); err != nil {
			t.Fatalf("write tar header %s: %v", name, err)
		}
		if _, err := tw.Write(content); err != nil {
			t.Fatalf("write tar body %s: %v", name, err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatalf("close tar: %v", err)
	}
	if err := gzw.Close(); err != nil {
		t.Fatalf("close gzip: %v", err)
	}
	sum := sha256.Sum256(buf.Bytes())
	return buf.Bytes(), hex.EncodeToString(sum[:])
}

func TestCompareVersions(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"2.26", "2.27", -1},
		{"v2.26", "v2.27", -1},
		{"2.9", "2.10", -1},
		{"2.26", "2.26", 0},
		{"v2.26", "2.26.0", 0},
		{"2.27", "2.26", 1},
		{"3.0", "2.99", 1},
	}
	for _, tc := range cases {
		if got := compareVersions(tc.a, tc.b); got != tc.want {
			t.Fatalf("compareVersions(%q, %q) = %d, want %d", tc.a, tc.b, got, tc.want)
		}
	}
}

func TestCanSelfUpdateFor(t *testing.T) {
	if !canSelfUpdateFor("linux", "amd64") {
		t.Fatal("linux/amd64 should allow self-update")
	}
	if !canSelfUpdateFor("openwrt", "arm64") {
		t.Fatal("openwrt/arm64 should allow self-update")
	}
	if !canSelfUpdateFor("openwrt", "arm") {
		t.Fatal("openwrt/arm (armv7) should allow self-update")
	}
	if canSelfUpdateFor("docker", "amd64") {
		t.Fatal("docker should NOT allow self-update")
	}
	if canSelfUpdateFor("darwin", "arm64") {
		t.Fatal("darwin should NOT allow self-update")
	}
	if canSelfUpdateFor("linux", "mips64") {
		t.Fatal("unsupported arch should NOT allow self-update")
	}
}

func TestIsAllowedUpdateURL(t *testing.T) {
	if !isAllowedUpdateURL("https://api.github.com/repos/liandu2024/AnGe-Panel/releases/latest", "") {
		t.Fatal("api.github.com should be allowed")
	}
	if !isAllowedUpdateURL("https://objects.githubusercontent.com/some/asset", "") {
		t.Fatal("objects.githubusercontent.com should be allowed")
	}
	if isAllowedUpdateURL("http://github.com/liandu2024/AnGe-Panel/releases/latest", "") {
		t.Fatal("plain http github.com should be rejected")
	}
	if isAllowedUpdateURL("https://evil.example.com/ange-panel.tar.gz", "") {
		t.Fatal("untrusted host should be rejected")
	}
	if !isAllowedUpdateURL("http://127.0.0.1:18080/releases/latest", "127.0.0.1") {
		t.Fatal("explicit extraAllowedHost should be allowed")
	}
}

func TestParseSHA256SumsAndChangelog(t *testing.T) {
	validSum := strings.Repeat("a", 64)
	content := "# comment\n" + validSum + "  ange-panel_2.27_linux_amd64.tar.gz\n" + strings.Repeat("b", 64) + " *./ange-panel_2.27_linux_arm64.tar.gz\n"

	got, err := parseSHA256Sums(content, "ange-panel_2.27_linux_amd64.tar.gz")
	if err != nil || got != validSum {
		t.Fatalf("parseSHA256Sums amd64 = (%q, %v), want %q", got, err, validSum)
	}
	gotArm, err := parseSHA256Sums(content, "ange-panel_2.27_linux_arm64.tar.gz")
	if err != nil || gotArm != strings.Repeat("b", 64) {
		t.Fatalf("parseSHA256Sums arm64 = (%q, %v)", gotArm, err)
	}
	if _, err := parseSHA256Sums(content, "missing.tar.gz"); err == nil {
		t.Fatal("expected error for missing filename")
	}

	md := "# 更新说明\n\n## v2.27\n- 支持自动更新\n- 优化性能\n\n## v2.26\n- 旧版本\n"
	sec := extractChangelogSection(md, "v2.27")
	if !strings.Contains(sec, "支持自动更新") || strings.Contains(sec, "旧版本") {
		t.Fatalf("unexpected extracted section: %q", sec)
	}
}

func TestCheckUpdateHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mux := http.NewServeMux()
	mux.HandleFunc("/releases/latest", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(githubReleasePayload{
			TagName:     "v2.27",
			Name:        "v2.27",
			Body:        "## v2.27\n- Linux/OpenWrt 自动更新\n- 问题修复",
			HTMLURL:     "https://github.com/liandu2024/AnGe-Panel/releases/tag/v2.27",
			PublishedAt: "2026-12-06T04:00:00Z",
			Assets: []githubReleaseAsset{
				{
					Name:               "ange-panel_2.27_linux_amd64.tar.gz",
					Size:               123456,
					BrowserDownloadURL: "http://" + r.Host + "/download/ange-panel_2.27_linux_amd64.tar.gz",
				},
				{
					Name:               "SHA256SUMS.txt",
					Size:               256,
					BrowserDownloadURL: "http://" + r.Host + "/download/SHA256SUMS.txt",
				},
			},
		})
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	deps := newDefaultUpdateDeps()
	deps.currentVersion = func() string { return "2.26" }
	deps.runtimeEnv = func() string { return "openwrt" }
	deps.goArch = func() string { return "amd64" }
	deps.apiURL = func() string { return srv.URL + "/releases/latest" }

	r := gin.New()
	about := &About{}
	r.POST("/check", func(c *gin.Context) { about.checkUpdateWith(c, deps) })

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/check", nil)
	r.ServeHTTP(w, req)

	var resp struct {
		Code int               `json:"code"`
		Data UpdateCheckResult `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal check resp: %v (body=%s)", err, w.Body.String())
	}
	if resp.Code != 0 {
		t.Fatalf("expected code=0, got %d (%s)", resp.Code, w.Body.String())
	}
	if !resp.Data.HasUpdate || !resp.Data.CanSelfUpdate {
		t.Fatalf("expected hasUpdate=true & canSelfUpdate=true, got %+v", resp.Data)
	}
	if resp.Data.CurrentVersion != "2.26" || resp.Data.LatestVersion != "2.27" {
		t.Fatalf("unexpected versions: %+v", resp.Data)
	}
	if !strings.Contains(resp.Data.ReleaseNotes, "自动更新") {
		t.Fatalf("expected release notes, got %q", resp.Data.ReleaseNotes)
	}

	// 已是最新版本时 hasUpdate=false
	deps.currentVersion = func() string { return "2.27" }
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, httptest.NewRequest(http.MethodPost, "/check", nil))
	var resp2 struct {
		Code int               `json:"code"`
		Data UpdateCheckResult `json:"data"`
	}
	if err := json.Unmarshal(w2.Body.Bytes(), &resp2); err != nil {
		t.Fatalf("unmarshal resp2: %v", err)
	}
	if resp2.Data.HasUpdate {
		t.Fatalf("expected hasUpdate=false when already 2.27, got %+v", resp2.Data)
	}
}

func TestApplyUpdateEndToEndAndGuards(t *testing.T) {
	gin.SetMode(gin.TestMode)

	newBinaryContent := []byte("#!/bin/sh\necho 'AnGe-Panel v2.27 (linux/amd64, go1.23)'\n")
	archiveBytes, archiveSHA := buildTestTarGz(t, map[string][]byte{
		"ange-panel":         newBinaryContent,
		"ange-panel.service": []byte("[Unit]\nDescription=AnGe-Panel\n"),
	})

	serveChecksum := archiveSHA
	mux := http.NewServeMux()
	mux.HandleFunc("/releases/latest", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(githubReleasePayload{
			TagName: "v2.27",
			Body:    "- 自动更新测试",
			Assets: []githubReleaseAsset{
				{
					Name:               "ange-panel_2.27_linux_amd64.tar.gz",
					Size:               int64(len(archiveBytes)),
					BrowserDownloadURL: "http://" + r.Host + "/download/ange-panel_2.27_linux_amd64.tar.gz",
				},
				{
					Name:               "SHA256SUMS.txt",
					Size:               128,
					BrowserDownloadURL: "http://" + r.Host + "/download/SHA256SUMS.txt",
				},
			},
		})
	})
	mux.HandleFunc("/download/ange-panel_2.27_linux_amd64.tar.gz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(archiveBytes)
	})
	mux.HandleFunc("/download/SHA256SUMS.txt", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(serveChecksum + "  ange-panel_2.27_linux_amd64.tar.gz\n"))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	tmpDir := t.TempDir()
	exePath := filepath.Join(tmpDir, "ange-panel")
	origContent := []byte("OLD_BINARY_v2.26")
	if err := os.WriteFile(exePath, origContent, 0755); err != nil {
		t.Fatalf("write orig exe: %v", err)
	}

	about := &About{}

	// 1. Docker 环境拒绝自更新
	t.Run("docker rejected", func(t *testing.T) {
		updateApplyRunning.Store(false)
		deps := newDefaultUpdateDeps()
		deps.runtimeEnv = func() string { return "docker" }
		deps.goArch = func() string { return "amd64" }
		r := gin.New()
		r.POST("/apply", func(c *gin.Context) { about.applyUpdateWith(c, deps) })
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/apply", nil))
		var resp map[string]any
		_ = json.Unmarshal(w.Body.Bytes(), &resp)
		if resp["code"].(float64) == 0 {
			t.Fatalf("docker should be rejected, got %s", w.Body.String())
		}
	})

	// 2. SHA256 不匹配拒绝替换且保留旧文件
	t.Run("sha256 mismatch rejected", func(t *testing.T) {
		updateApplyRunning.Store(false)
		serveChecksum = strings.Repeat("0", 64)
		defer func() { serveChecksum = archiveSHA }()

		deps := newDefaultUpdateDeps()
		deps.currentVersion = func() string { return "2.26" }
		deps.runtimeEnv = func() string { return "linux" }
		deps.goArch = func() string { return "amd64" }
		deps.apiURL = func() string { return srv.URL + "/releases/latest" }
		deps.executablePath = func() (string, error) { return exePath, nil }

		r := gin.New()
		r.POST("/apply", func(c *gin.Context) { about.applyUpdateWith(c, deps) })
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/apply", nil))
		var resp map[string]any
		_ = json.Unmarshal(w.Body.Bytes(), &resp)
		if resp["code"].(float64) == 0 {
			t.Fatalf("expected sha256 mismatch error, got %s", w.Body.String())
		}
		got, _ := os.ReadFile(exePath)
		if !bytes.Equal(got, origContent) {
			t.Fatalf("old binary should remain intact after sha mismatch")
		}
	})

	// 3. 新二进制自检失败拒绝替换且清理临时文件
	t.Run("binary self-check failure rejected", func(t *testing.T) {
		updateApplyRunning.Store(false)
		deps := newDefaultUpdateDeps()
		deps.currentVersion = func() string { return "2.26" }
		deps.runtimeEnv = func() string { return "openwrt" }
		deps.goArch = func() string { return "amd64" }
		deps.apiURL = func() string { return srv.URL + "/releases/latest" }
		deps.executablePath = func() (string, error) { return exePath, nil }
		deps.verifyBinary = func(ctx context.Context, binPath string) error {
			return errors.New("bad exec format")
		}

		r := gin.New()
		r.POST("/apply", func(c *gin.Context) { about.applyUpdateWith(c, deps) })
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/apply", nil))
		var resp map[string]any
		_ = json.Unmarshal(w.Body.Bytes(), &resp)
		if resp["code"].(float64) == 0 {
			t.Fatalf("expected verify error, got %s", w.Body.String())
		}
		got, _ := os.ReadFile(exePath)
		if !bytes.Equal(got, origContent) {
			t.Fatalf("old binary should remain intact after verify failure")
		}
		entries, _ := os.ReadDir(tmpDir)
		if len(entries) != 1 {
			t.Fatalf("expected no leftover temp files, got %d entries", len(entries))
		}
	})

	// 4. 完整成功路径：下载 -> SHA256 -> 解压 -> 自检 -> 原子替换 -> 触发重启
	t.Run("full atomic update success", func(t *testing.T) {
		updateApplyRunning.Store(false)
		defer updateApplyRunning.Store(false)

		restartedCh := make(chan string, 1)
		deps := newDefaultUpdateDeps()
		deps.currentVersion = func() string { return "2.26" }
		deps.runtimeEnv = func() string { return "openwrt" }
		deps.goArch = func() string { return "amd64" }
		deps.apiURL = func() string { return srv.URL + "/releases/latest" }
		deps.executablePath = func() (string, error) { return exePath, nil }
		deps.verifyBinary = func(ctx context.Context, binPath string) error {
			b, err := os.ReadFile(binPath)
			if err != nil || !bytes.Contains(b, []byte("AnGe-Panel v2.27")) {
				return errors.New("unexpected staged content")
			}
			return nil
		}
		deps.restartDelay = 10 * time.Millisecond
		deps.triggerRestart = func(p string) {
			restartedCh <- p
		}

		r := gin.New()
		r.POST("/apply", func(c *gin.Context) { about.applyUpdateWith(c, deps) })
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/apply", nil))

		var resp struct {
			Code int `json:"code"`
			Data struct {
				CurrentVersion string `json:"currentVersion"`
				TargetVersion  string `json:"targetVersion"`
				Restarting     bool   `json:"restarting"`
			} `json:"data"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
			t.Fatalf("unmarshal apply resp: %v (body=%s)", err, w.Body.String())
		}
		if resp.Code != 0 || !resp.Data.Restarting || resp.Data.TargetVersion != "2.27" {
			t.Fatalf("unexpected apply response: %+v (%s)", resp, w.Body.String())
		}

		got, err := os.ReadFile(exePath)
		if err != nil {
			t.Fatalf("read replaced exe: %v", err)
		}
		if !bytes.Equal(got, newBinaryContent) {
			t.Fatalf("expected replaced binary content, got %q", string(got))
		}

		select {
		case p := <-restartedCh:
			if p != exePath {
				t.Fatalf("expected restart with %q, got %q", exePath, p)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("timed out waiting for triggerRestart callback")
		}
	})
}

func TestApplyUpdateRequiresAdmin(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	about := &About{}
	r.POST("/apply", middleware.AdminInterceptor, about.ApplyUpdate)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/apply", nil))
	var resp map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resp["code"].(float64) == 0 {
		t.Fatalf("expected non-admin to be rejected, got %s", w.Body.String())
	}
}
