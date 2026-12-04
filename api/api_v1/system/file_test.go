package system

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sun-panel/global"
	"sun-panel/lib/iniConfig"
	"sun-panel/models"
	"testing"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

func TestFileDeleteRefProtectionAndPathSafety(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tmpDir := t.TempDir()
	db, err := gorm.Open(sqlite.Open(filepath.Join(tmpDir, "file.db")), &gorm.Config{
		NamingStrategy: schema.NamingStrategy{SingularTable: true},
	})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(&models.User{}, &models.File{}, &models.ItemIcon{}); err != nil {
		t.Fatalf("automigrate: %v", err)
	}

	prevDB := global.Db
	prevCfg := global.Config
	global.Db = db
	uploadsDir := filepath.Join(tmpDir, "uploads")
	_ = os.MkdirAll(uploadsDir, 0755)
	confPath := filepath.Join(tmpDir, "conf.ini")
	_ = os.WriteFile(confPath, []byte("[base]\nsource_path="+uploadsDir+"\n"), 0644)
	global.Config = iniConfig.NewIniConfig(confPath)
	t.Cleanup(func() {
		global.Db = prevDB
		global.Config = prevCfg
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
	})

	u := models.User{Username: "fuser", Name: "FUser", Status: 1, Role: 1}
	db.Create(&u)

	iconFile := filepath.Join(uploadsDir, "used.png")
	unusedFile := filepath.Join(uploadsDir, "unused.png")
	_ = os.WriteFile(iconFile, []byte("png"), 0644)
	_ = os.WriteFile(unusedFile, []byte("png"), 0644)

	fUsed := models.File{UserId: u.ID, FileName: "used.png", Ext: ".png", Src: iconFile, FileType: "icon"}
	fUnused := models.File{UserId: u.ID, FileName: "unused.png", Ext: ".png", Src: unusedFile, FileType: "icon"}
	db.Create(&fUsed)
	db.Create(&fUnused)

	// Reference fUsed in ItemIcon
	iconJSON, _ := json.Marshal(map[string]any{"itemType": 2, "src": publicURLFromStoredPath(iconFile)})
	db.Create(&models.ItemIcon{UserId: u.ID, Title: "MyApp", Url: "https://example.com", IconJson: string(iconJSON), ItemIconGroupId: 1})

	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set("userInfo", u)
		c.Next()
	})
	api := FileApi{}
	r.POST("/deletes", api.Deletes)

	// 1. Deleting referenced icon must fail and preserve disk file
	b1, _ := json.Marshal(map[string]any{"ids": []uint{fUsed.ID}})
	w1 := httptest.NewRecorder()
	req1 := httptest.NewRequest(http.MethodPost, "/deletes", bytes.NewReader(b1))
	req1.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w1, req1)
	var resp1 struct {
		Code int    `json:"code"`
		Msg  string `json:"msg"`
	}
	_ = json.Unmarshal(w1.Body.Bytes(), &resp1)
	if resp1.Code == 0 {
		t.Fatalf("expected referenced icon delete to be blocked")
	}
	if _, err := os.Stat(iconFile); err != nil {
		t.Fatalf("referenced icon file should still exist on disk")
	}

	// 2. Deleting unreferenced icon must succeed and remove disk file
	b2, _ := json.Marshal(map[string]any{"ids": []uint{fUnused.ID}})
	w2 := httptest.NewRecorder()
	req2 := httptest.NewRequest(http.MethodPost, "/deletes", bytes.NewReader(b2))
	req2.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w2, req2)
	var resp2 struct {
		Code int `json:"code"`
	}
	_ = json.Unmarshal(w2.Body.Bytes(), &resp2)
	if resp2.Code != 0 {
		t.Fatalf("expected unused icon delete to succeed, got %s", w2.Body.String())
	}
	if _, err := os.Stat(unusedFile); !os.IsNotExist(err) {
		t.Fatalf("unused icon file should be removed from disk")
	}

	// 3. Path traversal guard
	if isPathWithinBaseDir(uploadsDir, filepath.Join(tmpDir, "outside.txt")) {
		t.Fatalf("expected outside path to be rejected")
	}
	if !isPathWithinBaseDir(uploadsDir, filepath.Join(uploadsDir, "sub", "a.png")) {
		t.Fatalf("expected inside path to be allowed")
	}
}
