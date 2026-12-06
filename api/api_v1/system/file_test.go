package system

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sun-panel/global"
	"sun-panel/lib/iniConfig"
	"sun-panel/models"
	"sync"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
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
	if err := db.AutoMigrate(&models.User{}, &models.File{}, &models.ItemIcon{}, &models.UserConfig{}); err != nil {
		t.Fatalf("automigrate: %v", err)
	}

	prevDB := global.Db
	prevModelsDB := models.Db
	prevCfg := global.Config
	if sqlDB, err := db.DB(); err == nil {
		sqlDB.SetMaxOpenConns(1)
	}
	global.Db = db
	models.Db = db
	uploadsDir := filepath.Join(tmpDir, "uploads")
	_ = os.MkdirAll(uploadsDir, 0755)
	confPath := filepath.Join(tmpDir, "conf.ini")
	_ = os.WriteFile(confPath, []byte("[base]\nsource_path="+uploadsDir+"\n"), 0644)
	global.Config = iniConfig.NewIniConfig(confPath)
	t.Cleanup(func() {
		global.Db = prevDB
		models.Db = prevModelsDB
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
	r.POST("/list", api.GetList)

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

	// 4. Wallpaper currently configured as desktop background must report inUse=true and resist deletion
	wpFile := filepath.Join(uploadsDir, "bg.png")
	_ = os.WriteFile(wpFile, []byte("png"), 0644)
	fWp := models.File{UserId: u.ID, FileName: "bg.png", Ext: ".png", Src: wpFile, FileType: "wallpaper"}
	db.Create(&fWp)

	panelJSON, _ := json.Marshal(map[string]any{
		"backgroundImageSrc": publicURLFromStoredPath(wpFile),
	})
	db.Create(&models.UserConfig{UserId: u.ID, PanelJson: string(panelJSON)})

	listBody, _ := json.Marshal(map[string]any{"fileType": "wallpaper"})
	wList := httptest.NewRecorder()
	reqList := httptest.NewRequest(http.MethodPost, "/list", bytes.NewReader(listBody))
	reqList.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(wList, reqList)
	var listResp struct {
		Code int `json:"code"`
		Data struct {
			List []struct {
				ID       uint     `json:"id"`
				InUse    bool     `json:"inUse"`
				RefCount int      `json:"refCount"`
				Refs     []string `json:"refs"`
			} `json:"list"`
		} `json:"data"`
	}
	if err := json.Unmarshal(wList.Body.Bytes(), &listResp); err != nil {
		t.Fatalf("decode list resp: %v", err)
	}
	if listResp.Code != 0 || len(listResp.Data.List) != 1 || !listResp.Data.List[0].InUse || listResp.Data.List[0].RefCount != 1 {
		t.Fatalf("expected wallpaper to report inUse=true refCount=1, got %s", wList.Body.String())
	}

	delWpBody, _ := json.Marshal(map[string]any{"ids": []uint{fWp.ID}})
	wDelWp := httptest.NewRecorder()
	reqDelWp := httptest.NewRequest(http.MethodPost, "/deletes", bytes.NewReader(delWpBody))
	reqDelWp.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(wDelWp, reqDelWp)
	var delWpResp struct {
		Code int    `json:"code"`
		Msg  string `json:"msg"`
	}
	_ = json.Unmarshal(wDelWp.Body.Bytes(), &delWpResp)
	if delWpResp.Code == 0 {
		t.Fatalf("expected active wallpaper delete to be blocked")
	}
	if _, err := os.Stat(wpFile); err != nil {
		t.Fatalf("active wallpaper file should remain on disk")
	}

	// 5. Icon referenced with query string (?v=2) must also be normalized and protected
	qsFile := filepath.Join(uploadsDir, "queried.png")
	_ = os.WriteFile(qsFile, []byte("png"), 0644)
	fQs := models.File{UserId: u.ID, FileName: "queried.png", Ext: ".png", Src: qsFile, FileType: "icon"}
	db.Create(&fQs)
	qsIconJSON, _ := json.Marshal(map[string]any{"itemType": 2, "src": publicURLFromStoredPath(qsFile) + "?v=2#frag"})
	db.Create(&models.ItemIcon{UserId: u.ID, Title: "QueryApp", Url: "https://query.example", IconJson: string(qsIconJSON), ItemIconGroupId: 1})

	delQsBody, _ := json.Marshal(map[string]any{"ids": []uint{fQs.ID}})
	wDelQs := httptest.NewRecorder()
	reqDelQs := httptest.NewRequest(http.MethodPost, "/deletes", bytes.NewReader(delQsBody))
	reqDelQs.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(wDelQs, reqDelQs)
	var delQsResp struct {
		Code int `json:"code"`
	}
	_ = json.Unmarshal(wDelQs.Body.Bytes(), &delQsResp)
	if delQsResp.Code == 0 {
		t.Fatalf("expected icon referenced with query string to be protected from deletion")
	}
}

func TestUploadImgRejectsMaliciousSVGAndConcurrentSafe(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tmpDir := t.TempDir()
	db, err := gorm.Open(sqlite.Open(filepath.Join(tmpDir, "upload.db")), &gorm.Config{
		NamingStrategy: schema.NamingStrategy{SingularTable: true},
	})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(&models.User{}, &models.File{}); err != nil {
		t.Fatalf("automigrate: %v", err)
	}

	prevDB := global.Db
	prevModelsDB := models.Db
	prevCfg := global.Config
	if sqlDB, err := db.DB(); err == nil {
		sqlDB.SetMaxOpenConns(1)
	}
	global.Db = db
	models.Db = db
	uploadsDir := filepath.Join(tmpDir, "uploads")
	_ = os.MkdirAll(uploadsDir, 0755)
	confPath := filepath.Join(tmpDir, "conf.ini")
	_ = os.WriteFile(confPath, []byte("[base]\nsource_path="+uploadsDir+"\n"), 0644)
	global.Config = iniConfig.NewIniConfig(confPath)
	t.Cleanup(func() {
		global.Db = prevDB
		models.Db = prevModelsDB
		global.Config = prevCfg
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
	})

	u := models.User{Username: "upuser", Name: "UpUser", Status: 1, Role: 1}
	db.Create(&u)

	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set("userInfo", u)
		c.Next()
	})
	api := FileApi{}
	r.POST("/upload", api.UploadImg)

	postUpload := func(filename string, content []byte) int {
		var buf bytes.Buffer
		mw := multipart.NewWriter(&buf)
		fw, err := mw.CreateFormFile("imgfile", filename)
		if err != nil {
			t.Fatalf("create form file: %v", err)
		}
		_, _ = fw.Write(content)
		_ = mw.Close()

		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/upload", &buf)
		req.Header.Set("Content-Type", mw.FormDataContentType())
		r.ServeHTTP(w, req)
		var resp struct {
			Code int `json:"code"`
		}
		_ = json.Unmarshal(w.Body.Bytes(), &resp)
		return resp.Code
	}

	// 1. XML 命名空间 script 与实体编码 javascript: 均应被拒绝
	maliciousSVGs := [][]byte{
		[]byte(`<svg xmlns="http://www.w3.org/2000/svg"><svg:script>alert(1)</svg:script></svg>`),
		[]byte(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink"><a xlink:href="&#106;avascript:alert(1)"><rect width="10" height="10"/></a></svg>`),
		[]byte(`<svg xmlns="http://www.w3.org/2000/svg"><foreignObject><body onload="alert(1)"/></foreignObject></svg>`),
	}
	for idx, payload := range maliciousSVGs {
		if code := postUpload("evil.svg", payload); code == 0 {
			t.Fatalf("expected malicious svg #%d to be rejected", idx)
		}
	}

	// 2. 并发上传合法安全 SVG（含竞态检测，验证 allowedImageExtSet 只读安全无 race）
	safeSVG := []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><circle cx="12" cy="12" r="10"/></svg>`)
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if code := postUpload("safe.svg", safeSVG); code != 0 {
				t.Errorf("expected safe svg upload ok, got code=%d", code)
			}
		}()
	}
	wg.Wait()
}
