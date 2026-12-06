package system

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sun-panel/global"
	"sun-panel/lib/cache"
	"sun-panel/lib/cmn"
	"sun-panel/models"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

func TestLoginBcryptAndLegacyMD5SeamlessUpgrade(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tmpDir := t.TempDir()
	db, err := gorm.Open(sqlite.Open(filepath.Join(tmpDir, "login.db")), &gorm.Config{
		NamingStrategy: schema.NamingStrategy{SingularTable: true},
	})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(&models.User{}); err != nil {
		t.Fatalf("automigrate: %v", err)
	}

	prevDB := global.Db
	prevModelsDB := models.Db
	prevUserToken := global.UserToken
	prevCUserToken := global.CUserToken
	prevSysSetting := global.SystemSetting
	global.Db = db
	models.Db = db
	global.UserToken = cache.NewGoCache[models.User](time.Hour, time.Minute)
	global.CUserToken = cache.NewGoCache[string](time.Hour, time.Minute)
	global.SystemSetting = nil
	t.Cleanup(func() {
		global.Db = prevDB
		models.Db = prevModelsDB
		global.UserToken = prevUserToken
		global.CUserToken = prevCUserToken
		global.SystemSetting = prevSysSetting
		loginAttemptMu.Lock()
		loginAttemptMap = make(map[string]loginAttemptRecord)
		loginUserAttemptMap = make(map[string]loginAttemptRecord)
		loginAttemptMu.Unlock()
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
	})

	// 1. 创建使用旧版三重 MD5 哈希的存量账号
	legacyPwd := "LegacyPass123"
	u := models.User{
		Username: "legacy_admin",
		Password: cmn.PasswordEncryption(legacyPwd),
		Name:     "LegacyAdmin",
		Status:   1,
		Role:     1,
	}
	if err := db.Create(&u).Error; err != nil {
		t.Fatalf("create legacy user: %v", err)
	}
	if cmn.IsBcryptHash(u.Password) {
		t.Fatalf("expected legacy hash not to be bcrypt initially")
	}

	r := gin.New()
	api := LoginApi{}
	r.POST("/login", api.Login)

	postLogin := func(username, password, remoteIP string) (int, string) {
		raw, _ := json.Marshal(map[string]string{
			"username": username,
			"password": password,
		})
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewReader(raw))
		req.Header.Set("Content-Type", "application/json")
		req.RemoteAddr = remoteIP + ":12345"
		r.ServeHTTP(w, req)
		var resp struct {
			Code int    `json:"code"`
			Msg  string `json:"msg"`
		}
		_ = json.Unmarshal(w.Body.Bytes(), &resp)
		return resp.Code, resp.Msg
	}

	// 2. 使用原明文密码登录应成功，并在数据库中无感升级为 bcrypt 哈希
	if code, msg := postLogin("legacy_admin", legacyPwd, "198.51.100.1"); code != 0 {
		t.Fatalf("expected legacy MD5 login ok, got code=%d msg=%q", code, msg)
	}
	var upgraded models.User
	db.First(&upgraded, u.ID)
	if !cmn.IsBcryptHash(upgraded.Password) {
		t.Fatalf("expected password automatically upgraded to bcrypt hash, got %q", upgraded.Password)
	}

	// 3. 升级后再次使用同一明文密码登录仍应成功
	if code, msg := postLogin("legacy_admin", legacyPwd, "198.51.100.1"); code != 0 {
		t.Fatalf("expected bcrypt login ok, got code=%d msg=%q", code, msg)
	}

	// 4. 错误密码应返回 1003 且超过账号维度限流阈值后拦截（跨不同源 IP 同样拦截）
	for i := 0; i < loginMaxFailsPerUser; i++ {
		ip := "203.0.113." + string(rune('1'+(i%9)))
		code, _ := postLogin("legacy_admin", "WrongPassword", ip)
		if code == 0 {
			t.Fatalf("expected wrong password rejected on attempt #%d", i)
		}
	}
	if code, _ := postLogin("legacy_admin", legacyPwd, "198.51.100.99"); code == 0 {
		t.Fatalf("expected account-level brute-force rate limit to block login after %d failures", loginMaxFailsPerUser)
	}
}
