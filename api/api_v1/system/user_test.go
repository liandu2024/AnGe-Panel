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

func TestUpdatePasswordMinLengthFour(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tmpDir := t.TempDir()
	db, err := gorm.Open(sqlite.Open(filepath.Join(tmpDir, "user.db")), &gorm.Config{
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
	global.Db = db
	models.Db = db
	global.UserToken = cache.NewGoCache[models.User](time.Hour, time.Minute)
	global.CUserToken = cache.NewGoCache[string](time.Hour, time.Minute)
	t.Cleanup(func() {
		global.Db = prevDB
		models.Db = prevModelsDB
		global.UserToken = prevUserToken
		global.CUserToken = prevCUserToken
		pwdFailMu.Lock()
		pwdFailMap = make(map[uint]loginAttemptRecord)
		pwdFailMu.Unlock()
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
	})

	hashedOld, err := cmn.HashPassword("1234")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}
	u := models.User{
		Username: "u123",
		Password: hashedOld,
		Name:     "User",
		Status:   1,
		Role:     2,
	}
	if err := db.Create(&u).Error; err != nil {
		t.Fatalf("create user: %v", err)
	}

	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set("userInfo", u)
		c.Next()
	})
	api := UserApi{}
	r.POST("/user/updatePassword", api.UpdatePasssword)

	postUpdate := func(oldPwd, newPwd string) (int, string) {
		raw, _ := json.Marshal(map[string]string{
			"oldPassword": oldPwd,
			"newPassword": newPwd,
		})
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/user/updatePassword", bytes.NewReader(raw))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)
		var resp struct {
			Code int    `json:"code"`
			Msg  string `json:"msg"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
			t.Fatalf("decode response failed: %v", err)
		}
		return resp.Code, resp.Msg
	}

	// 3 位新密码被拒绝
	if code, _ := postUpdate("1234", "999"); code == 0 {
		t.Fatalf("expected 3-char new password to be rejected")
	}

	// 4 位新密码修改成功
	if code, msg := postUpdate("1234", "5678"); code != 0 {
		t.Fatalf("expected 4-char new password to succeed, got code=%d msg=%s", code, msg)
	}

	var refreshed models.User
	if err := db.Where("id = ?", u.ID).First(&refreshed).Error; err != nil {
		t.Fatalf("reload user: %v", err)
	}
	if ok, _ := cmn.VerifyPassword(refreshed.Password, "5678"); !ok {
		t.Fatalf("expected updated password '5678' to verify")
	}
}
