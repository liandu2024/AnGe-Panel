package openness

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sun-panel/global"
	"sun-panel/lib/cmn/systemSetting"
	"sun-panel/models"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

func setupOpennessTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	gin.SetMode(gin.TestMode)

	dbPath := filepath.Join(t.TempDir(), "openness_test.db")
	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{
		NamingStrategy: schema.NamingStrategy{SingularTable: true},
	})
	if err != nil {
		t.Fatalf("open sqlite failed: %v", err)
	}
	if err := db.AutoMigrate(&models.User{}, &models.UserConfig{}, &models.SystemSetting{}); err != nil {
		t.Fatalf("automigrate failed: %v", err)
	}

	prevDB := global.Db
	prevModelsDB := models.Db
	prevSetting := global.SystemSetting
	global.Db = db
	models.Db = db
	global.SystemSetting = nil

	t.Cleanup(func() {
		global.Db = prevDB
		models.Db = prevModelsDB
		global.SystemSetting = prevSetting
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
	})
	return db
}

func TestLoginConfigAppearanceWhitelistAndDefaults(t *testing.T) {
	db := setupOpennessTestDB(t)
	api := Openness{}
	r := gin.New()
	r.GET("/loginConfig", api.LoginConfig)

	// 1. 空库场景应返回默认安全外观配置
	wEmpty := httptest.NewRecorder()
	r.ServeHTTP(wEmpty, httptest.NewRequest(http.MethodGet, "/loginConfig", nil))
	if wEmpty.Code != http.StatusOK {
		t.Fatalf("expected 200 on empty db, got %d", wEmpty.Code)
	}
	var respEmpty struct {
		Code int `json:"code"`
		Data struct {
			LoginAppearance LoginAppearance `json:"loginAppearance"`
		} `json:"data"`
	}
	if err := json.Unmarshal(wEmpty.Body.Bytes(), &respEmpty); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if respEmpty.Code != 0 ||
		respEmpty.Data.LoginAppearance.CleanCanvasMode != false ||
		respEmpty.Data.LoginAppearance.BackgroundBlur != 20 ||
		respEmpty.Data.LoginAppearance.GlobalRadiusPx != 16 ||
		respEmpty.Data.LoginAppearance.ControlBgOpacity != 35 ||
		respEmpty.Data.LoginAppearance.BackgroundMaskLight != 0.1 ||
		respEmpty.Data.LoginAppearance.BackgroundMaskDark != 0.6 {
		t.Fatalf("unexpected default loginAppearance: %+v", respEmpty.Data.LoginAppearance)
	}

	// 2. 主管理员配置壁纸与全局圆角：仅返回白名单外观字段，绝不暴露其他敏感字段
	admin := models.User{Username: "admin", Name: "Admin", Status: 1, Role: 1}
	normal := models.User{Username: "user", Name: "User", Status: 1, Role: 2}
	db.Create(&normal)
	db.Create(&admin)

	db.Create(&models.UserConfig{
		UserId:    normal.ID,
		PanelJson: `{"cleanCanvasMode":true,"globalRadiusPx":4}`,
	})
	db.Create(&models.UserConfig{
		UserId: admin.ID,
		PanelJson: `{
			"cleanCanvasMode": false,
			"backgroundImageSrc": "/uploads/wallpaper/bg.webp",
			"backgroundBlur": 8,
			"backgroundMaskNumber": 0.35,
			"backgroundMaskLight": 0.1,
			"backgroundMaskDark": 0.65,
			"globalRadiusEnabled": true,
			"globalRadiusPx": 18,
			"controlBgOpacity": 65,
			"footerHtml": "<b>secret-footer</b>",
			"logoText": "PrivateTitle"
		}`,
	})

	wAdmin := httptest.NewRecorder()
	r.ServeHTTP(wAdmin, httptest.NewRequest(http.MethodGet, "/loginConfig", nil))
	rawBody := wAdmin.Body.String()
	if wAdmin.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", wAdmin.Code)
	}
	var respAdmin struct {
		Code int `json:"code"`
		Data struct {
			LoginAppearance LoginAppearance `json:"loginAppearance"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(rawBody), &respAdmin); err != nil {
		t.Fatalf("unmarshal admin resp failed: %v", err)
	}
	got := respAdmin.Data.LoginAppearance
	if got.CleanCanvasMode != false ||
		got.BackgroundImageSrc != "/uploads/wallpaper/bg.webp" ||
		got.BackgroundBlur != 8 ||
		got.BackgroundMaskNumber != 0.35 ||
		got.BackgroundMaskLight != 0.1 ||
		got.BackgroundMaskDark != 0.65 ||
		got.GlobalRadiusEnabled != true ||
		got.GlobalRadiusPx != 18 ||
		got.ControlBgOpacity != 65 {
		t.Fatalf("unexpected admin loginAppearance: %+v", got)
	}
	// 确认非白名单字段（如 footerHtml / logoText）未泄漏
	if containsAny(rawBody, "secret-footer", "PrivateTitle") {
		t.Fatalf("non-whitelisted panel fields leaked in loginConfig response: %s", rawBody)
	}

	// 3. 危险背景图协议与越界数值应被过滤和夹紧
	db.Model(&models.UserConfig{}).Where("user_id = ?", admin.ID).Update("panel_json", `{
		"cleanCanvasMode": false,
		"backgroundImageSrc": "javascript:alert(1)",
		"backgroundBlur": 999,
		"backgroundMaskNumber": -2,
		"backgroundMaskLight": -0.5,
		"backgroundMaskDark": 1.5,
		"globalRadiusEnabled": false,
		"globalRadiusPx": 80,
		"controlBgOpacity": 150
	}`)
	wUnsafe := httptest.NewRecorder()
	r.ServeHTTP(wUnsafe, httptest.NewRequest(http.MethodGet, "/loginConfig", nil))
	var respUnsafe struct {
		Code int `json:"code"`
		Data struct {
			LoginAppearance LoginAppearance `json:"loginAppearance"`
		} `json:"data"`
	}
	if err := json.Unmarshal(wUnsafe.Body.Bytes(), &respUnsafe); err != nil {
		t.Fatalf("unmarshal unsafe resp failed: %v", err)
	}
	gotUnsafe := respUnsafe.Data.LoginAppearance
	if gotUnsafe.BackgroundImageSrc != "" {
		t.Fatalf("expected unsafe backgroundImageSrc stripped, got %q", gotUnsafe.BackgroundImageSrc)
	}
	if gotUnsafe.BackgroundBlur != 40 || gotUnsafe.BackgroundMaskNumber != 0 || gotUnsafe.BackgroundMaskLight != 0 || gotUnsafe.BackgroundMaskDark != 0.9 || gotUnsafe.GlobalRadiusEnabled != false || gotUnsafe.GlobalRadiusPx != 30 || gotUnsafe.ControlBgOpacity != 100 {
		t.Fatalf("expected clamped appearance values, got %+v", gotUnsafe)
	}
}

func containsAny(s string, subs ...string) bool {
	for _, sub := range subs {
		for i := 0; i+len(sub) <= len(s); i++ {
			if s[i:i+len(sub)] == sub {
				return true
			}
		}
	}
	return false
}

func TestLoginConfigPublicVisitEnabledFlag(t *testing.T) {
	db := setupOpennessTestDB(t)
	global.SystemSetting = &systemSetting.SystemSettingCache{}

	api := Openness{}
	r := gin.New()
	r.GET("/loginConfig", api.LoginConfig)

	fetchFlag := func() bool {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/loginConfig", nil))
		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", w.Code)
		}
		var resp struct {
			Code int `json:"code"`
			Data struct {
				PublicVisitEnabled bool `json:"publicVisitEnabled"`
			} `json:"data"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil || resp.Code != 0 {
			t.Fatalf("unexpected loginConfig response: %s", w.Body.String())
		}
		return resp.Data.PublicVisitEnabled
	}

	// 1. 未设置公开账号时必须为 false
	if fetchFlag() {
		t.Fatalf("expected publicVisitEnabled=false when unset")
	}

	// 2. 设置启用状态用户为公开账号时返回 true
	activeUser := models.User{Username: "pub_active", Name: "PublicActive", Status: 1, Role: 1}
	disabledUser := models.User{Username: "pub_disabled", Name: "PublicDisabled", Status: 2, Role: 2}
	db.Create(&activeUser)
	db.Create(&disabledUser)

	if err := global.SystemSetting.Set(systemSetting.PANEL_PUBLIC_USER_ID, activeUser.ID); err != nil {
		t.Fatalf("set active public user failed: %v", err)
	}
	if !fetchFlag() {
		t.Fatalf("expected publicVisitEnabled=true for active public user")
	}

	// 3. 公开账号被停用时返回 false
	if err := global.SystemSetting.Set(systemSetting.PANEL_PUBLIC_USER_ID, disabledUser.ID); err != nil {
		t.Fatalf("set disabled public user failed: %v", err)
	}
	if fetchFlag() {
		t.Fatalf("expected publicVisitEnabled=false for disabled public user")
	}

	// 4. 取消公开账号设置后返回 false
	if err := global.SystemSetting.Set(systemSetting.PANEL_PUBLIC_USER_ID, nil); err != nil {
		t.Fatalf("unset public user failed: %v", err)
	}
	if fetchFlag() {
		t.Fatalf("expected publicVisitEnabled=false after unset")
	}
}
