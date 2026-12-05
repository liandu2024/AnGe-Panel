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
