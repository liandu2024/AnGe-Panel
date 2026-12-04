package middleware

import (
	"testing"
	"time"
)

func TestParseSessionValueNeverExpiresByAge(t *testing.T) {
	issuedAt := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	encoded := EncodeSessionValue("btoken-abc123", issuedAt)

	// 即使签发已过去多年，仍保持有效（不再有 7 天上限）
	gotToken, keepVal, valid := ParseSessionValue(encoded, issuedAt.Add(3650*24*time.Hour))
	if !valid || gotToken != "btoken-abc123" || keepVal != encoded {
		t.Fatalf("expected long-lived session valid, got valid=%v token=%q keep=%q", valid, gotToken, keepVal)
	}

	// 兼容旧版纯 bToken
	legacyToken, legacyKeep, legacyValid := ParseSessionValue("legacy-btoken", time.Now())
	if !legacyValid || legacyToken != "legacy-btoken" || legacyKeep != "legacy-btoken" {
		t.Fatalf("expected legacy session valid, got valid=%v token=%q", legacyValid, legacyToken)
	}

	// 空值或损坏格式仍需拒绝
	for _, bad := range []string{"", "v2||", "v2|notanumber|tok", "v2|12345|"} {
		if _, _, ok := ParseSessionValue(bad, time.Now()); ok {
			t.Fatalf("expected malformed session %q rejected", bad)
		}
	}
}
