package initialize

import (
	"flag"
	"os"
	"path/filepath"
	"sun-panel/global"
	"testing"
)

func TestResolveListenAddrPriorityAndValidation(t *testing.T) {
	// 1. 默认值 3005
	addr, host, port, err := ResolveListenAddr("", "", "", "", "", "")
	if err != nil || addr != ":3005" || host != "" || port != 3005 {
		t.Fatalf("default failed: addr=%q host=%q port=%d err=%v", addr, host, port, err)
	}

	// 2. conf.ini 生效
	addr, host, port, err = ResolveListenAddr("", "", "127.0.0.1", "", "", "8080")
	if err != nil || addr != "127.0.0.1:8080" || host != "127.0.0.1" || port != 8080 {
		t.Fatalf("cfg priority failed: addr=%q host=%q port=%d err=%v", addr, host, port, err)
	}

	// 3. 环境变量覆盖 conf.ini
	addr, host, port, err = ResolveListenAddr("", "0.0.0.0", "127.0.0.1", "", "9090", "8080")
	if err != nil || addr != "0.0.0.0:9090" || host != "0.0.0.0" || port != 9090 {
		t.Fatalf("env priority failed: addr=%q host=%q port=%d err=%v", addr, host, port, err)
	}

	// 4. CLI 覆盖 ENV 与 conf.ini（含 IPv6 带/不带方括号）
	addr, host, port, err = ResolveListenAddr("[::1]", "0.0.0.0", "127.0.0.1", "18080", "9090", "8080")
	if err != nil || addr != "[::1]:18080" || host != "::1" || port != 18080 {
		t.Fatalf("cli priority ipv6 failed: addr=%q host=%q port=%d err=%v", addr, host, port, err)
	}

	// 5. 非法端口全部拒绝
	for _, bad := range []string{"0", "-1", "65536", "99999", "abc", "3005a"} {
		if _, _, _, err := ResolveListenAddr("", "", "", bad, "", ""); err == nil {
			t.Fatalf("expected error for invalid port %q, got nil", bad)
		}
	}
}

func TestParseRuntimeFlags(t *testing.T) {
	fs := flag.NewFlagSet("test", flag.ContinueOnError)
	opts, err := ParseRuntimeFlags(fs, []string{
		"-port", "8888",
		"-host", "192.168.1.1",
		"-data-dir", "/tmp/ange-data",
		"-web-dir", "/tmp/ange-web",
		"-log-file=false",
	})
	if err != nil {
		t.Fatalf("ParseRuntimeFlags failed: %v", err)
	}
	if opts.Port != "8888" || opts.Host != "192.168.1.1" || opts.DataDir != "/tmp/ange-data" || opts.WebDir != "/tmp/ange-web" {
		t.Fatalf("unexpected parsed options: %+v", opts)
	}
	if !opts.LogFileSet || opts.LogFile != false {
		t.Fatalf("expected LogFileSet=true and LogFile=false, got %+v", opts)
	}

	// 未显式传 -log-file 时 LogFileSet 应为 false
	fs2 := flag.NewFlagSet("test2", flag.ContinueOnError)
	opts2, err := ParseRuntimeFlags(fs2, []string{"-port=9000"})
	if err != nil {
		t.Fatalf("ParseRuntimeFlags #2 failed: %v", err)
	}
	if opts2.LogFileSet {
		t.Fatalf("expected LogFileSet=false when flag omitted")
	}
	if opts2.Port != "9000" {
		t.Fatalf("expected port 9000, got %q", opts2.Port)
	}
}

func TestParseBoolEnv(t *testing.T) {
	cases := map[string]bool{
		"1": true, "true": true, "TRUE": true, "yes": true, "on": true,
		"0": false, "false": false, "FALSE": false, "no": false, "off": false,
	}
	for raw, want := range cases {
		if got := parseBoolEnv(raw, !want); got != want {
			t.Fatalf("parseBoolEnv(%q) = %v, want %v", raw, got, want)
		}
	}
	if got := parseBoolEnv("invalid", true); !got {
		t.Fatalf("expected fallback default true")
	}
}

func TestApplyRuntimeOptionsDataDirSwitch(t *testing.T) {
	origCwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	origWebDir := global.WebDir
	origDataDir := global.DataDir
	origSeedDir := global.SeedDir
	origLogToFile := global.LogToFile
	origListenHost := global.ListenHost
	origListenPort := global.ListenPort
	t.Cleanup(func() {
		_ = os.Chdir(origCwd)
		global.WebDir = origWebDir
		global.DataDir = origDataDir
		global.SeedDir = origSeedDir
		global.LogToFile = origLogToFile
		global.ListenHost = origListenHost
		global.ListenPort = origListenPort
	})

	targetDataDir := filepath.Join(t.TempDir(), "custom-data")
	t.Setenv("ANGE_LOG_FILE", "false")

	if err := ApplyRuntimeOptions(RuntimeOptions{
		DataDir: targetDataDir,
		Port:    "13005",
		Host:    "127.0.0.1",
	}); err != nil {
		t.Fatalf("ApplyRuntimeOptions failed: %v", err)
	}

	curCwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd after switch: %v", err)
	}
	realTarget, _ := filepath.EvalSymlinks(targetDataDir)
	realCur, _ := filepath.EvalSymlinks(curCwd)
	if realTarget != realCur {
		t.Fatalf("expected cwd switched to %q, got %q", realTarget, realCur)
	}
	if global.LogToFile {
		t.Fatalf("expected ANGE_LOG_FILE=false to disable file logging")
	}
	if global.ListenPort != "13005" || global.ListenHost != "127.0.0.1" {
		t.Fatalf("unexpected listen overrides: host=%q port=%q", global.ListenHost, global.ListenPort)
	}
}
