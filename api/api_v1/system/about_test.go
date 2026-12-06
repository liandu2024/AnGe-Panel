package system

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestDetectRuntimeEnvWith(t *testing.T) {
	noFiles := func(string) bool { return false }
	hasFile := func(target string) func(string) bool {
		return func(p string) bool { return p == target }
	}

	if got := detectRuntimeEnvWith("", "docker", "linux", noFiles); got != "docker" {
		t.Fatalf("expected docker via ISDOCKER, got %q", got)
	}
	if got := detectRuntimeEnvWith("", "", "linux", hasFile("/.dockerenv")); got != "docker" {
		t.Fatalf("expected docker via /.dockerenv, got %q", got)
	}
	if got := detectRuntimeEnvWith("", "", "linux", hasFile("/run/.containerenv")); got != "docker" {
		t.Fatalf("expected docker via /run/.containerenv, got %q", got)
	}
	if got := detectRuntimeEnvWith("", "", "linux", hasFile("/etc/openwrt_release")); got != "openwrt" {
		t.Fatalf("expected openwrt via /etc/openwrt_release, got %q", got)
	}
	if got := detectRuntimeEnvWith("", "", "linux", hasFile("/etc/openwrt_version")); got != "openwrt" {
		t.Fatalf("expected openwrt via /etc/openwrt_version, got %q", got)
	}
	if got := detectRuntimeEnvWith("", "", "linux", noFiles); got != "linux" {
		t.Fatalf("expected linux, got %q", got)
	}
	if got := detectRuntimeEnvWith("", "", "darwin", noFiles); got != "darwin" {
		t.Fatalf("expected darwin, got %q", got)
	}
	if got := detectRuntimeEnvWith("OpenWrt", "", "darwin", noFiles); got != "openwrt" {
		t.Fatalf("expected env override openwrt, got %q", got)
	}
	if got := detectRuntimeEnvWith("invalid", "", "linux", noFiles); got != "linux" {
		t.Fatalf("expected invalid env override ignored, got %q", got)
	}
}

func TestDetectOSReleaseAndArchLabel(t *testing.T) {
	if got := formatArchLabel("amd64"); got != "x64" {
		t.Fatalf("amd64 -> %q, want x64", got)
	}
	if got := formatArchLabel("arm64"); got != "arm64" {
		t.Fatalf("arm64 -> %q, want arm64", got)
	}
	if got := formatArchLabel("arm"); got != "armv7" {
		t.Fatalf("arm -> %q, want armv7", got)
	}

	// OpenWrt release
	gotOwrt := detectOSReleaseWith("", "openwrt", "linux", func(p string) string {
		if p == "/etc/openwrt_release" {
			return "DISTRIB_ID='OpenWrt'\nDISTRIB_RELEASE='25.12.5'\nDISTRIB_DESCRIPTION='OpenWrt 25.12.5'\n"
		}
		return ""
	})
	if gotOwrt != "25.12.5" {
		t.Fatalf("expected openwrt 25.12.5, got %q", gotOwrt)
	}

	// Ubuntu Linux release
	gotUbt := detectOSReleaseWith("", "linux", "linux", func(p string) string {
		if p == "/etc/os-release" {
			return "ID=ubuntu\nNAME=\"Ubuntu\"\nVERSION_ID=\"24.04\"\n"
		}
		return ""
	})
	if gotUbt != "Ubuntu 24.04" {
		t.Fatalf("expected Ubuntu 24.04, got %q", gotUbt)
	}

	// Docker Alpine release
	gotAlpine := detectOSReleaseWith("", "docker", "linux", func(p string) string {
		if p == "/etc/os-release" {
			return "ID=alpine\nNAME=\"Alpine Linux\"\nVERSION_ID=3.21.3\n"
		}
		return ""
	})
	if gotAlpine != "Alpine 3.21.3" {
		t.Fatalf("expected Alpine 3.21.3, got %q", gotAlpine)
	}
}

func TestAboutGetReturnsRuntimeDetails(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	aboutAPI := About{}
	r.POST("/about", aboutAPI.Get)

	t.Setenv("ANGE_RUNTIME_ENV", "openwrt")
	t.Setenv("ANGE_OS_RELEASE", "25.12.5")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/about", nil))

	var resp struct {
		Code int `json:"code"`
		Data struct {
			AppName     string `json:"appName"`
			VersionName string `json:"versionName"`
			VersionCode int    `json:"versionCode"`
			RuntimeEnv  string `json:"runtimeEnv"`
			OSRelease   string `json:"osRelease"`
			GoArch      string `json:"goArch"`
			ArchLabel   string `json:"archLabel"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil || resp.Code != 0 {
		t.Fatalf("unexpected /about response: %s", w.Body.String())
	}
	if resp.Data.AppName != "AnGe-Panel" || resp.Data.RuntimeEnv != "openwrt" || resp.Data.OSRelease != "25.12.5" || resp.Data.ArchLabel == "" {
		t.Fatalf("unexpected about data: %+v", resp.Data)
	}
}
