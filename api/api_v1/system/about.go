package system

import (
	"os"
	"regexp"
	"runtime"
	"strings"
	"sun-panel/api/api_v1/common/apiReturn"
	"sun-panel/global"
	"sun-panel/lib/cmn"

	"github.com/gin-gonic/gin"
)

type About struct {
}

var macProductVersionRe = regexp.MustCompile(`(?s)<key>ProductVersion</key>\s*<string>([^<]+)</string>`)

// detectRuntimeEnv 根据构建标记与宿主环境自动识别当前运行形态：
//   - "docker": Docker / 容器环境（构建标记 ISDOCKER 或存在 /.dockerenv / /run/.containerenv）
//   - "openwrt": OpenWrt / ImmortalWrt / iStoreOS（Linux 且存在 /etc/openwrt_release 或 /etc/openwrt_version）
//   - "linux": 其他原生 Linux 发行版
//   - 其他平台回退 runtime.GOOS（如 "darwin" / "windows"）
func detectRuntimeEnv() string {
	return detectRuntimeEnvWith(
		os.Getenv("ANGE_RUNTIME_ENV"),
		global.ISDOCKER,
		runtime.GOOS,
		func(path string) bool {
			_, err := os.Stat(path)
			return err == nil
		},
	)
}

func detectRuntimeEnvWith(envOverride, isDocker, goos string, fileExists func(string) bool) string {
	switch strings.ToLower(strings.TrimSpace(envOverride)) {
	case "docker", "openwrt", "linux":
		return strings.ToLower(strings.TrimSpace(envOverride))
	}

	if strings.TrimSpace(isDocker) != "" || fileExists("/.dockerenv") || fileExists("/run/.containerenv") {
		return "docker"
	}

	if goos == "linux" {
		if fileExists("/etc/openwrt_release") || fileExists("/etc/openwrt_version") {
			return "openwrt"
		}
		return "linux"
	}

	return goos
}

func formatArchLabel(goarch string) string {
	switch strings.ToLower(strings.TrimSpace(goarch)) {
	case "amd64":
		return "x64"
	case "arm64":
		return "arm64"
	case "arm":
		return "armv7"
	case "386":
		return "x86"
	default:
		return strings.TrimSpace(goarch)
	}
}

func parseKVRelease(content string) map[string]string {
	res := make(map[string]string)
	for _, rawLine := range strings.Split(content, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		idx := strings.IndexByte(line, '=')
		if idx <= 0 {
			continue
		}
		k := strings.TrimSpace(line[:idx])
		v := strings.TrimSpace(line[idx+1:])
		v = strings.Trim(v, `"'`)
		if k != "" && v != "" {
			res[k] = v
		}
	}
	return res
}

func detectOSRelease(runtimeEnv string) string {
	return detectOSReleaseWith(
		os.Getenv("ANGE_OS_RELEASE"),
		runtimeEnv,
		runtime.GOOS,
		func(p string) string {
			b, err := os.ReadFile(p)
			if err != nil {
				return ""
			}
			return string(b)
		},
	)
}

func detectOSReleaseWith(envOverride, runtimeEnv, goos string, readFile func(string) string) string {
	if v := strings.TrimSpace(envOverride); v != "" {
		return v
	}

	if runtimeEnv == "openwrt" {
		if raw := readFile("/etc/openwrt_release"); raw != "" {
			kv := parseKVRelease(raw)
			if rel := strings.TrimSpace(kv["DISTRIB_RELEASE"]); rel != "" {
				desc := kv["DISTRIB_DESCRIPTION"]
				if strings.Contains(strings.ToLower(desc), "istoreos") {
					return "iStoreOS " + rel
				}
				return rel
			}
		}
		if raw := strings.TrimSpace(readFile("/etc/openwrt_version")); raw != "" {
			return raw
		}
	}

	if goos == "linux" || runtimeEnv == "linux" || runtimeEnv == "docker" || runtimeEnv == "openwrt" {
		if raw := readFile("/etc/os-release"); raw != "" {
			kv := parseKVRelease(raw)
			name := strings.TrimSpace(kv["NAME"])
			ver := strings.TrimSpace(kv["VERSION_ID"])
			id := strings.ToLower(strings.TrimSpace(kv["ID"]))
			switch {
			case id == "ubuntu":
				name = "Ubuntu"
			case id == "debian":
				name = "Debian"
			case id == "alpine":
				name = "Alpine"
			case id == "centos":
				name = "CentOS"
			case id == "rocky":
				name = "Rocky"
			case id == "almalinux":
				name = "AlmaLinux"
			case id == "fedora":
				name = "Fedora"
			case id == "arch":
				name = "Arch"
			case id == "openwrt":
				if ver != "" {
					return ver
				}
				name = "OpenWrt"
			}
			if name != "" && ver != "" {
				return name + " " + ver
			}
			if name != "" {
				return name
			}
			if pretty := strings.TrimSpace(kv["PRETTY_NAME"]); pretty != "" {
				return pretty
			}
		}
	}

	if goos == "darwin" {
		if raw := readFile("/System/Library/CoreServices/SystemVersion.plist"); raw != "" {
			if m := macProductVersionRe.FindStringSubmatch(raw); len(m) == 2 {
				return "macOS " + strings.TrimSpace(m[1])
			}
		}
		return "macOS"
	}

	if goos == "windows" {
		return "Windows"
	}
	return ""
}

func (a *About) Get(c *gin.Context) {
	version := cmn.GetSysVersionInfo()
	env := detectRuntimeEnv()
	apiReturn.SuccessData(c, gin.H{
		"appName":       "AnGe-Panel",
		"versionName":   strings.TrimSpace(version.Version),
		"versionCode":   version.Version_code,
		"runtimeEnv":    env,
		"osRelease":     detectOSRelease(env),
		"goArch":        runtime.GOARCH,
		"archLabel":     formatArchLabel(runtime.GOARCH),
		"canSelfUpdate": canSelfUpdateFor(env, runtime.GOARCH),
	})
}
