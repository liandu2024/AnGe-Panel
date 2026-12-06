package assets

import (
	"embed"
	"fmt"
	"io/fs"
	"strings"
	"sync"
)

// localAssetsFS 作为子包单元测试（main 未执行）时的兜底内嵌源。
//go:embed version conf.example.ini lang/zh-cn.ini lang/en-us.ini
var localAssetsFS embed.FS

var (
	rootMu     sync.RWMutex
	rootEmbed  fs.FS
)

// RegisterEmbeddedFS 由 main 包在启动期注册仓库根目录内嵌文件系统，
// 确保读取到的永远是最新真实的 conf/conf.example.ini、lang/*.ini 与 assets/version。
func RegisterEmbeddedFS(fsys fs.FS) {
	rootMu.Lock()
	rootEmbed = fsys
	rootMu.Unlock()
}

// Asset 保持与历史 go-bindata 生成函数兼容的读取签名，
// 支持诸如 "assets/version"、"assets/conf.example.ini"、"assets/lang/zh-cn.ini"。
func Asset(name string) ([]byte, error) {
	clean := strings.TrimPrefix(strings.TrimSpace(name), "/")
	rel := strings.TrimPrefix(clean, "assets/")

	rootMu.RLock()
	rfs := rootEmbed
	rootMu.RUnlock()

	if rfs != nil {
		var rootCandidates []string
		switch rel {
		case "conf.example.ini":
			rootCandidates = []string{"conf/conf.example.ini", clean}
		case "version":
			rootCandidates = []string{"assets/version", clean}
		default:
			if strings.HasPrefix(rel, "lang/") {
				rootCandidates = []string{rel, clean}
			} else {
				rootCandidates = []string{clean, rel}
			}
		}
		for _, candidate := range rootCandidates {
			if data, err := fs.ReadFile(rfs, candidate); err == nil {
				return data, nil
			}
		}
	}

	if data, err := fs.ReadFile(localAssetsFS, rel); err == nil {
		return data, nil
	}
	return nil, fmt.Errorf("asset %s not found", name)
}
