package panel

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sun-panel/global"
	"sun-panel/lib/cache"
	"sun-panel/lib/cmn"
	"sun-panel/models"
	"testing"
	"time"
)

func TestUsersCreateAndUpdateLengthValidation(t *testing.T) {
	db, _ := setupPanelTestEnv(t)

	prevModelsDB := models.Db
	prevUserToken := global.UserToken
	models.Db = db
	global.UserToken = cache.NewGoCache[models.User](time.Hour, time.Minute)
	t.Cleanup(func() {
		models.Db = prevModelsDB
		global.UserToken = prevUserToken
	})

	admin := models.User{
		Username: "admin",
		Password: cmn.PasswordEncryption("admin123"),
		Name:     "Admin",
		Status:   1,
		Role:     1,
	}
	if err := db.Create(&admin).Error; err != nil {
		t.Fatalf("create admin failed: %v", err)
	}

	r := newTestRouterWithUser(admin)
	api := UsersApi{}
	r.POST("/users/create", api.Create)
	r.POST("/users/update", api.Update)

	postJSON := func(path string, body map[string]any) (int, string) {
		raw, _ := json.Marshal(body)
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(raw))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)
		var resp struct {
			Code int    `json:"code"`
			Msg  string `json:"msg"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
			t.Fatalf("decode response from %s failed: %v (body=%s)", path, err, w.Body.String())
		}
		return resp.Code, resp.Msg
	}

	// 3 字符账号被拒绝
	if code, _ := postJSON("/users/create", map[string]any{
		"username": "abc",
		"password": "1234",
		"name":     "Short",
		"role":     2,
	}); code == 0 {
		t.Fatalf("expected 3-char username to be rejected")
	}

	// 3 位密码被拒绝
	if code, _ := postJSON("/users/create", map[string]any{
		"username": "abcd",
		"password": "123",
		"name":     "ShortPwd",
		"role":     2,
	}); code == 0 {
		t.Fatalf("expected 3-char password to be rejected")
	}

	// 4 字符账号 + 4 位密码创建成功
	if code, msg := postJSON("/users/create", map[string]any{
		"username": "abcd",
		"password": "1234",
		"name":     "Four",
		"role":     2,
	}); code != 0 {
		t.Fatalf("expected 4-char username and 4-char password to succeed, got code=%d msg=%s", code, msg)
	}

	var created models.User
	if err := db.Where("username = ?", "abcd").First(&created).Error; err != nil {
		t.Fatalf("query created user failed: %v", err)
	}
	if ok, _ := cmn.VerifyPassword(created.Password, "1234"); !ok {
		t.Fatalf("expected created password '1234' to verify")
	}

	// 编辑时 3 字符账号被拒绝
	if code, _ := postJSON("/users/update", map[string]any{
		"id":       created.ID,
		"username": "xyz",
		"name":     "Updated",
		"role":     2,
	}); code == 0 {
		t.Fatalf("expected 3-char username update to be rejected")
	}

	// 编辑时 3 位密码被拒绝
	if code, _ := postJSON("/users/update", map[string]any{
		"id":       created.ID,
		"username": "wxyz",
		"password": "999",
		"name":     "Updated",
		"role":     2,
	}); code == 0 {
		t.Fatalf("expected 3-char password update to be rejected")
	}

	// 编辑时 4 字符账号 + 4 位密码更新成功
	if code, msg := postJSON("/users/update", map[string]any{
		"id":       created.ID,
		"username": "wxyz",
		"password": "5678",
		"name":     "Updated",
		"role":     2,
	}); code != 0 {
		t.Fatalf("expected 4-char username and 4-char password update to succeed, got code=%d msg=%s", code, msg)
	}

	var updated models.User
	if err := db.Where("id = ?", created.ID).First(&updated).Error; err != nil {
		t.Fatalf("query updated user failed: %v", err)
	}
	if updated.Username != "wxyz" {
		t.Fatalf("expected updated username 'wxyz', got %q", updated.Username)
	}
	if ok, _ := cmn.VerifyPassword(updated.Password, "5678"); !ok {
		t.Fatalf("expected updated password '5678' to verify")
	}
}

func TestUsersDeleteAndRecreateSameUsername(t *testing.T) {
	db, _ := setupPanelTestEnv(t)
	if err := db.AutoMigrate(&models.ModuleConfig{}); err != nil {
		t.Fatalf("automigrate module_config failed: %v", err)
	}

	prevModelsDB := models.Db
	prevUserToken := global.UserToken
	models.Db = db
	global.UserToken = cache.NewGoCache[models.User](time.Hour, time.Minute)
	t.Cleanup(func() {
		models.Db = prevModelsDB
		global.UserToken = prevUserToken
	})

	admin := models.User{
		Username: "admin",
		Password: cmn.PasswordEncryption("admin123"),
		Name:     "Admin",
		Status:   1,
		Role:     1,
	}
	if err := db.Create(&admin).Error; err != nil {
		t.Fatalf("create admin failed: %v", err)
	}

	r := newTestRouterWithUser(admin)
	api := UsersApi{}
	r.POST("/users/create", api.Create)
	r.POST("/users/update", api.Update)
	r.POST("/users/deletes", api.Deletes)

	postJSON := func(path string, body map[string]any) (int, string) {
		raw, _ := json.Marshal(body)
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(raw))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)
		var resp struct {
			Code int    `json:"code"`
			Msg  string `json:"msg"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
			t.Fatalf("decode response from %s failed: %v (body=%s)", path, err, w.Body.String())
		}
		return resp.Code, resp.Msg
	}

	// 1. 创建 -> 删除 -> 立即重建同名账号
	if code, msg := postJSON("/users/create", map[string]any{
		"username": "lihong",
		"password": "password123",
		"name":     "lihong",
		"role":     2,
	}); code != 0 {
		t.Fatalf("initial create failed: code=%d msg=%s", code, msg)
	}

	var first models.User
	if err := db.Where("username = ?", "lihong").First(&first).Error; err != nil {
		t.Fatalf("query created lihong failed: %v", err)
	}

	if code, msg := postJSON("/users/deletes", map[string]any{
		"userIds": []uint{first.ID},
	}); code != 0 {
		t.Fatalf("delete lihong failed: code=%d msg=%s", code, msg)
	}

	// 确认已物理删除，不再残留软删除占位行
	var unscopedCount int64
	if err := db.Unscoped().Model(&models.User{}).Where("username = ?", "lihong").Count(&unscopedCount).Error; err != nil {
		t.Fatalf("unscoped count failed: %v", err)
	}
	if unscopedCount != 0 {
		t.Fatalf("expected user 'lihong' to be hard-deleted, got count=%d", unscopedCount)
	}

	if code, msg := postJSON("/users/create", map[string]any{
		"username": "lihong",
		"password": "password456",
		"name":     "lihong2",
		"role":     2,
	}); code != 0 {
		t.Fatalf("recreate lihong after delete failed: code=%d msg=%s", code, msg)
	}

	// 2. 模拟历史老库遗留的软删除记录，新建同名账号应自动清理并成功创建
	legacyUser := models.User{
		Username: "legacy_ghost",
		Password: cmn.PasswordEncryption("123456"),
		Name:     "Legacy",
		Status:   1,
		Role:     2,
	}
	if err := db.Create(&legacyUser).Error; err != nil {
		t.Fatalf("seed legacy user failed: %v", err)
	}
	if err := db.Delete(&legacyUser).Error; err != nil {
		t.Fatalf("soft-delete legacy user failed: %v", err)
	}

	if code, msg := postJSON("/users/create", map[string]any{
		"username": "legacy_ghost",
		"password": "newpassword",
		"name":     "LegacyReborn",
		"role":     2,
	}); code != 0 {
		t.Fatalf("create over legacy soft-deleted user failed: code=%d msg=%s", code, msg)
	}

	// 3. 模拟历史老库软删除记录，将现有用户改名为该账号也应自动清理并成功更新
	legacyRename := models.User{
		Username: "legacy_rename",
		Password: cmn.PasswordEncryption("123456"),
		Name:     "RenameGhost",
		Status:   1,
		Role:     2,
	}
	if err := db.Create(&legacyRename).Error; err != nil {
		t.Fatalf("seed legacy rename user failed: %v", err)
	}
	if err := db.Delete(&legacyRename).Error; err != nil {
		t.Fatalf("soft-delete legacy rename user failed: %v", err)
	}

	var recreated models.User
	if err := db.Where("username = ?", "lihong").First(&recreated).Error; err != nil {
		t.Fatalf("query recreated lihong failed: %v", err)
	}
	if code, msg := postJSON("/users/update", map[string]any{
		"id":       recreated.ID,
		"username": "legacy_rename",
		"name":     "Renamed",
		"role":     2,
	}); code != 0 {
		t.Fatalf("update username over legacy soft-deleted user failed: code=%d msg=%s", code, msg)
	}
}
