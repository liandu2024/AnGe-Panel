package system

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestPickLatestExtensionRelease_PrefersNewestExtTagOverOlderPanelTag(t *testing.T) {
	releases := []githubReleasePayload{
		{
			TagName: "v2.31",
			HTMLURL: "https://github.com/liandu2024/AnGe-Panel/releases/tag/v2.31",
			Assets: []githubReleaseAsset{
				{
					Name:               "ange-panel_2.31_linux_amd64.tar.gz",
					Size:               12000000,
					BrowserDownloadURL: "https://github.com/liandu2024/AnGe-Panel/releases/download/v2.31/ange-panel_2.31_linux_amd64.tar.gz",
				},
			},
		},
		{
			TagName:     "ext-v1.0.2",
			HTMLURL:     "https://github.com/liandu2024/AnGe-Panel/releases/tag/ext-v1.0.2",
			PublishedAt: "2026-12-07T08:00:00Z",
			Assets: []githubReleaseAsset{
				{
					Name:               "ange-panel-extension.zip",
					Size:               84200,
					BrowserDownloadURL: "https://github.com/liandu2024/AnGe-Panel/releases/download/ext-v1.0.2/ange-panel-extension.zip",
				},
			},
		},
		{
			TagName: "v2.30",
			HTMLURL: "https://github.com/liandu2024/AnGe-Panel/releases/tag/v2.30",
			Assets: []githubReleaseAsset{
				{
					Name:               "ange-panel-extension.zip",
					Size:               83111,
					BrowserDownloadURL: "https://github.com/liandu2024/AnGe-Panel/releases/download/v2.30/ange-panel-extension.zip",
				},
			},
		},
	}

	info, ok := pickLatestExtensionRelease(releases)
	if !ok {
		t.Fatalf("expected extension release to be resolved")
	}
	if info.TagName != "ext-v1.0.2" || info.Version != "1.0.2" {
		t.Fatalf("expected tag=ext-v1.0.2 version=1.0.2, got tag=%q version=%q", info.TagName, info.Version)
	}
	if info.DownloadUrl != "https://github.com/liandu2024/AnGe-Panel/releases/download/ext-v1.0.2/ange-panel-extension.zip" {
		t.Fatalf("unexpected download url: %q", info.DownloadUrl)
	}
	if info.AssetSize != 84200 || info.Source != "github_api" {
		t.Fatalf("unexpected size/source: %+v", info)
	}
}

func TestPickLatestExtensionRelease_SkipsDraftAndUntrustedHosts(t *testing.T) {
	releases := []githubReleasePayload{
		{
			TagName: "ext-v9.9.9",
			Draft:   true,
			Assets: []githubReleaseAsset{
				{
					Name:               "ange-panel-extension.zip",
					BrowserDownloadURL: "https://github.com/liandu2024/AnGe-Panel/releases/download/ext-v9.9.9/ange-panel-extension.zip",
				},
			},
		},
		{
			TagName: "ext-v1.0.3",
			Assets: []githubReleaseAsset{
				{
					Name:               "ange-panel-extension.zip",
					BrowserDownloadURL: "https://evil.example.com/ange-panel-extension.zip",
				},
			},
		},
		{
			TagName: "v2.30",
			HTMLURL: "https://github.com/liandu2024/AnGe-Panel/releases/tag/v2.30",
			Assets: []githubReleaseAsset{
				{
					Name:               "ange-panel-extension_2.30.zip",
					Size:               83111,
					BrowserDownloadURL: "https://github.com/liandu2024/AnGe-Panel/releases/download/v2.30/ange-panel-extension_2.30.zip",
				},
			},
		},
	}

	info, ok := pickLatestExtensionRelease(releases)
	if !ok {
		t.Fatalf("expected fallback to valid v2.30 release")
	}
	if info.TagName != "v2.30" || info.Version != "2.30" {
		t.Fatalf("expected v2.30, got %+v", info)
	}
}

func TestResolveLatestExtensionRelease_HTTPAndFallback(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode([]githubReleasePayload{
			{
				TagName: "v2.30",
				HTMLURL: "https://github.com/liandu2024/AnGe-Panel/releases/tag/v2.30",
				Assets: []githubReleaseAsset{
					{
						Name:               "ange-panel-extension.zip",
						Size:               83111,
						BrowserDownloadURL: "https://github.com/liandu2024/AnGe-Panel/releases/download/v2.30/ange-panel-extension.zip",
					},
				},
			},
		})
	}))
	defer srv.Close()

	info, err := resolveLatestExtensionRelease(context.Background(), &http.Client{Timeout: 3 * time.Second}, srv.URL)
	if err != nil {
		t.Fatalf("resolve failed: %v", err)
	}
	if info.DownloadUrl != "https://github.com/liandu2024/AnGe-Panel/releases/download/v2.30/ange-panel-extension.zip" {
		t.Fatalf("unexpected resolved url: %+v", info)
	}

	// API 限流（403）时回退为 GitHub latest 固定下载直链
	rateSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
	}))
	defer rateSrv.Close()

	fb, err := resolveLatestExtensionRelease(context.Background(), &http.Client{Timeout: 3 * time.Second}, rateSrv.URL)
	if err == nil {
		t.Fatalf("expected error on 403")
	}
	if fb.Source != "fallback" || fb.DownloadUrl != defaultExtensionDownloadURL {
		t.Fatalf("unexpected fallback info: %+v", fb)
	}
}

func TestPickLatestExtensionRelease_DedicatedExtWinsEvenWhenListedAfterPanelReleases(t *testing.T) {
	// 复现 GitHub Releases API 实际排序：make_latest=false 的 ext-v1.0.1 被排在 v2.33 / v2.32 之后
	releases := []githubReleasePayload{
		{
			TagName:     "v2.33",
			HTMLURL:     "https://github.com/liandu2024/AnGe-Panel/releases/tag/v2.33",
			PublishedAt: "2026-12-06T10:36:03Z",
			Assets: []githubReleaseAsset{
				{
					Name:               "ange-panel-extension.zip",
					Size:               85163,
					BrowserDownloadURL: "https://github.com/liandu2024/AnGe-Panel/releases/download/v2.33/ange-panel-extension.zip",
				},
			},
		},
		{
			TagName:     "v2.32",
			HTMLURL:     "https://github.com/liandu2024/AnGe-Panel/releases/tag/v2.32",
			PublishedAt: "2026-12-06T10:13:32Z",
			Assets: []githubReleaseAsset{
				{
					Name:               "ange-panel-extension.zip",
					Size:               85163,
					BrowserDownloadURL: "https://github.com/liandu2024/AnGe-Panel/releases/download/v2.32/ange-panel-extension.zip",
				},
			},
		},
		{
			TagName:     "ext-v1.0.1",
			HTMLURL:     "https://github.com/liandu2024/AnGe-Panel/releases/tag/ext-v1.0.1",
			PublishedAt: "2026-12-06T12:19:37Z",
			Assets: []githubReleaseAsset{
				{
					Name:               "ange-panel-extension.zip",
					Size:               85197,
					BrowserDownloadURL: "https://github.com/liandu2024/AnGe-Panel/releases/download/ext-v1.0.1/ange-panel-extension.zip",
				},
			},
		},
		{
			TagName:     "ext-v1.0.2",
			HTMLURL:     "https://github.com/liandu2024/AnGe-Panel/releases/tag/ext-v1.0.2",
			PublishedAt: "2026-12-06T13:00:00Z",
			Assets: []githubReleaseAsset{
				{
					Name:               "ange-panel-extension.zip",
					Size:               85250,
					BrowserDownloadURL: "https://github.com/liandu2024/AnGe-Panel/releases/download/ext-v1.0.2/ange-panel-extension.zip",
				},
			},
		},
	}

	info, ok := pickLatestExtensionRelease(releases)
	if !ok {
		t.Fatalf("expected dedicated extension release to be resolved")
	}
	if info.TagName != "ext-v1.0.2" || info.Version != "1.0.2" {
		t.Fatalf("expected ext-v1.0.2, got tag=%q version=%q", info.TagName, info.Version)
	}
	if info.AssetSize != 85250 {
		t.Fatalf("expected size 85250, got %d", info.AssetSize)
	}
}
