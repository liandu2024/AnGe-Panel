package assets

import (
	"strings"
	"testing"
)

func TestAssetReadEmbeddedFiles(t *testing.T) {
	verBytes, err := Asset("assets/version")
	if err != nil || !strings.Contains(string(verBytes), "|") {
		t.Fatalf("expected valid assets/version, got %q err=%v", string(verBytes), err)
	}

	confBytes, err := Asset("assets/conf.example.ini")
	if err != nil || !strings.Contains(string(confBytes), "http_port=3005") || !strings.Contains(string(confBytes), "http_host") {
		t.Fatalf("expected up-to-date assets/conf.example.ini with http_host, err=%v", err)
	}

	for _, langFile := range []string{"assets/lang/zh-cn.ini", "assets/lang/en-us.ini"} {
		b, err := Asset(langFile)
		if err != nil || !strings.Contains(string(b), "[lang_info]") {
			t.Fatalf("expected valid %s, err=%v", langFile, err)
		}
	}
}
