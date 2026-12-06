package initialize

import (
	"flag"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sun-panel/global"
	"sun-panel/lib/cmn"
)

// RuntimeOptions 封装命令行启动参数。
type RuntimeOptions struct {
	Host          string
	Port          string
	DataDir       string
	WebDir        string
	LogFile       bool
	LogFileSet    bool
	ShowVersion   bool
	GenConfig     bool
	ResetPassword bool
}

// parseBoolEnv 解析常见布尔环境变量取值（1/0, true/false, yes/no, on/off）。
func parseBoolEnv(raw string, defaultVal bool) bool {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "1", "true", "yes", "on":
		return true
	case "0", "false", "no", "off":
		return false
	default:
		return defaultVal
	}
}

// ParseRuntimeFlags 解析 CLI 参数；支持 -port/-host/-data-dir/-web-dir/-log-file/-version/-config/-password-reset。
func ParseRuntimeFlags(fs *flag.FlagSet, args []string) (RuntimeOptions, error) {
	var opts RuntimeOptions
	fs.BoolVar(&opts.GenConfig, "config", false, "Generate configuration file (conf/conf.ini) and exit")
	fs.BoolVar(&opts.ResetPassword, "password-reset", false, "Reset the password of the first admin user and exit")
	fs.BoolVar(&opts.ShowVersion, "version", false, "Print version information and exit")
	fs.StringVar(&opts.Port, "port", "", "Custom HTTP listen port (1-65535), overrides ANGE_PORT and conf.ini")
	fs.StringVar(&opts.Host, "host", "", "Custom HTTP bind host (e.g. 0.0.0.0, 127.0.0.1, 192.168.1.1), overrides ANGE_HOST and conf.ini")
	fs.StringVar(&opts.DataDir, "data-dir", "", "Data directory storing conf/, database/, uploads/, runtime/ (overrides ANGE_DATA_DIR)")
	fs.StringVar(&opts.WebDir, "web-dir", "", "Optional external frontend directory overriding embedded web assets")
	fs.BoolVar(&opts.LogFile, "log-file", true, "Write rotating log file under runtime/runlog (set false for stdout-only journald/OpenWrt logread)")

	if err := fs.Parse(args); err != nil {
		return opts, err
	}
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "log-file" {
			opts.LogFileSet = true
		}
	})
	return opts, nil
}

// ResolveListenAddr 按优先级「CLI > 环境变量 > conf.ini > 默认值(3005)」解析并校验监听地址与端口。
func ResolveListenAddr(cliHost, envHost, cfgHost, cliPort, envPort, cfgPort string) (addr string, host string, port int, err error) {
	for _, h := range []string{cliHost, envHost, cfgHost} {
		if trimmed := strings.TrimSpace(h); trimmed != "" {
			host = trimmed
			break
		}
	}

	rawPort := ""
	for _, p := range []string{cliPort, envPort, cfgPort} {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			rawPort = trimmed
			break
		}
	}
	if rawPort == "" {
		rawPort = "3005"
	}

	port, err = strconv.Atoi(rawPort)
	if err != nil || port < 1 || port > 65535 {
		return "", "", 0, fmt.Errorf("invalid HTTP port %q: must be an integer between 1 and 65535", rawPort)
	}

	if host == "" {
		return fmt.Sprintf(":%d", port), "", port, nil
	}
	cleanHost := strings.TrimSuffix(strings.TrimPrefix(host, "["), "]")
	return net.JoinHostPort(cleanHost, strconv.Itoa(port)), cleanHost, port, nil
}

// ResolveEffectiveListenAddr 根据当前已加载的 CLI/ENV/conf.ini 解析最终生效的监听地址。
func ResolveEffectiveListenAddr() (addr string, host string, port int, err error) {
	cfgHost := ""
	cfgPort := ""
	if global.Config != nil {
		cfgHost = global.Config.GetValueString("base", "http_host")
		cfgPort = global.Config.GetValueString("base", "http_port")
	}
	return ResolveListenAddr(
		global.ListenHost,
		os.Getenv("ANGE_HOST"),
		cfgHost,
		global.ListenPort,
		os.Getenv("ANGE_PORT"),
		cfgPort,
	)
}

func dirHasFile(dir, rel string) bool {
	if strings.TrimSpace(dir) == "" {
		return false
	}
	st, err := os.Stat(filepath.Join(dir, rel))
	return err == nil && !st.IsDir()
}

func dirExists(dir string) bool {
	if strings.TrimSpace(dir) == "" {
		return false
	}
	st, err := os.Stat(dir)
	return err == nil && st.IsDir()
}

// ApplyRuntimeOptions 解析并应用运行时目录、日志与监听覆写参数。
// 必须在日志、配置与数据库初始化之前调用，以确保 -data-dir 和 -log-file 全链路生效。
func ApplyRuntimeOptions(opts RuntimeOptions) error {
	if opts.ShowVersion {
		v := cmn.GetSysVersionInfo()
		commitSuffix := ""
		if strings.TrimSpace(global.BUILDCOMMIT) != "" {
			commitSuffix = ", commit " + strings.TrimSpace(global.BUILDCOMMIT)
		}
		fmt.Printf("AnGe-Panel v%s (%s/%s, %s%s)\n", strings.TrimSpace(v.Version), runtime.GOOS, runtime.GOARCH, runtime.Version(), commitSuffix)
		os.Exit(0)
	}

	// 日志写入策略：显式 -log-file > ANGE_LOG_FILE > 默认 true
	if opts.LogFileSet {
		global.LogToFile = opts.LogFile
	} else if envLog, ok := os.LookupEnv("ANGE_LOG_FILE"); ok && strings.TrimSpace(envLog) != "" {
		global.LogToFile = parseBoolEnv(envLog, true)
	} else {
		global.LogToFile = true
	}

	global.ListenHost = strings.TrimSpace(opts.Host)
	global.ListenPort = strings.TrimSpace(opts.Port)

	origCwd, err := os.Getwd()
	if err != nil {
		origCwd = "."
	}
	execDir := ""
	if exePath, exeErr := os.Executable(); exeErr == nil {
		if resolved, symErr := filepath.EvalSymlinks(exePath); symErr == nil {
			exePath = resolved
		}
		execDir = filepath.Dir(exePath)
	}

	// 决定外部前端目录（显式 -web-dir / ANGE_WEB_DIR > origCwd/web > execDir/web；若均不存在则置空走内置 embed.FS）
	rawWebDir := strings.TrimSpace(opts.WebDir)
	if rawWebDir == "" {
		rawWebDir = strings.TrimSpace(os.Getenv("ANGE_WEB_DIR"))
	}
	if rawWebDir != "" {
		if absWeb, absErr := filepath.Abs(rawWebDir); absErr == nil {
			global.WebDir = absWeb
		} else {
			global.WebDir = rawWebDir
		}
	} else if dirHasFile(filepath.Join(origCwd, "web"), "index.html") {
		global.WebDir = filepath.Join(origCwd, "web")
	} else if dirHasFile(filepath.Join(execDir, "web"), "index.html") {
		global.WebDir = filepath.Join(execDir, "web")
	} else {
		global.WebDir = ""
	}

	// 决定数据目录：显式 -data-dir 始终生效；非 Docker 模式下支持 ANGE_DATA_DIR。
	// （Docker 容器内由 entrypoint.sh 通过 ANGE_DATA_DIR 建立 /app/* -> /data/* 软链，保持 CWD=/app 不变）
	rawDataDir := strings.TrimSpace(opts.DataDir)
	if rawDataDir == "" && global.ISDOCKER == "" {
		rawDataDir = strings.TrimSpace(os.Getenv("ANGE_DATA_DIR"))
	}

	// 在切换工作目录前先探测外部 seed 目录位置
	seedCandidates := []string{
		filepath.Join(origCwd, "seed"),
		filepath.Join(execDir, "seed"),
	}
	if rawDataDir != "" {
		if absData, absErr := filepath.Abs(rawDataDir); absErr == nil {
			rawDataDir = absData
		}
		seedCandidates = append(seedCandidates, filepath.Join(rawDataDir, "seed"))
	}
	global.SeedDir = ""
	for _, cand := range seedCandidates {
		if dirExists(cand) {
			global.SeedDir = cand
			break
		}
	}

	if rawDataDir != "" {
		if err := os.MkdirAll(rawDataDir, 0755); err != nil {
			return fmt.Errorf("failed to create data-dir %q: %w", rawDataDir, err)
		}
		if err := os.Chdir(rawDataDir); err != nil {
			return fmt.Errorf("failed to switch working directory to data-dir %q: %w", rawDataDir, err)
		}
		global.DataDir = rawDataDir
	} else {
		global.DataDir = origCwd
	}

	return nil
}
