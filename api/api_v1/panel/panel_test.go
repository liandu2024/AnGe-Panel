package panel

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sun-panel/api/api_v1/common/base"
	"sun-panel/global"
	"sun-panel/lib/iniConfig"
	"sun-panel/models"
	"sun-panel/models/datatype"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

type roundTripFunc func(req *http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func setupPanelTestEnv(t *testing.T) (*gorm.DB, string) {
	t.Helper()
	gin.SetMode(gin.TestMode)

	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")
	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{
		NamingStrategy: schema.NamingStrategy{SingularTable: true},
	})
	if err != nil {
		t.Fatalf("open sqlite failed: %v", err)
	}
	if err := db.AutoMigrate(&models.User{}, &models.UserConfig{}, &models.ItemIconGroup{}, &models.ItemIcon{}, &models.File{}); err != nil {
		t.Fatalf("automigrate failed: %v", err)
	}

	prevDB := global.Db
	prevCfg := global.Config
	global.Db = db

	confPath := filepath.Join(tmpDir, "conf.ini")
	uploadsDir := filepath.Join(tmpDir, "uploads")
	_ = os.MkdirAll(uploadsDir, 0755)
	_ = os.WriteFile(confPath, []byte("[base]\nsource_path="+uploadsDir+"\n"), 0644)
	global.Config = iniConfig.NewIniConfig(confPath)

	t.Cleanup(func() {
		global.Db = prevDB
		global.Config = prevCfg
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
	})
	return db, uploadsDir
}

func newTestRouterWithUser(user models.User) *gin.Engine {
	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set("userInfo", user)
		c.Next()
	})
	return r
}

func TestItemIconIDORAndScaleAndAggregate(t *testing.T) {
	db, _ := setupPanelTestEnv(t)

	u1 := models.User{Username: "user1", Name: "User1", Status: 1, Role: 2}
	u2 := models.User{Username: "user2", Name: "User2", Status: 1, Role: 2}
	db.Create(&u1)
	db.Create(&u2)

	g1 := models.ItemIconGroup{Title: "U1 Group", UserId: u1.ID, GroupType: "website", Sort: 1}
	g2 := models.ItemIconGroup{Title: "U2 Group", UserId: u2.ID, GroupType: "website", Sort: 1}
	db.Create(&g1)
	db.Create(&g2)

	api := ItemIcon{}
	r1 := newTestRouterWithUser(u1)
	r1.POST("/edit", api.Edit)
	r1.POST("/agg", api.GetListWithGroups)

	// 1. Create item with out-of-range scale (should clamp to 20)
	createBody, _ := json.Marshal(map[string]any{
		"title":           "GitHub",
		"url":             "https://github.com",
		"itemIconGroupId": g1.ID,
		"openMethod":      2,
		"icon": map[string]any{
			"itemType": 2,
			"src":      "/uploads/github.png",
			"scale":    45,
		},
	})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/edit", bytes.NewReader(createBody))
	req.Header.Set("Content-Type", "application/json")
	r1.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("create status = %d", w.Code)
	}
	var createResp struct {
		Code int             `json:"code"`
		Data models.ItemIcon `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &createResp); err != nil {
		t.Fatalf("unmarshal createResp: %v", err)
	}
	if createResp.Code != 0 || createResp.Data.ID == 0 {
		t.Fatalf("create failed: %+v", createResp)
	}
	if createResp.Data.Icon.Scale != datatype.IconScaleLimit {
		t.Fatalf("expected clamped scale %d, got %d", datatype.IconScaleLimit, createResp.Data.Icon.Scale)
	}

	// 2. IDOR attack: user2 tries to modify user1's item
	r2 := newTestRouterWithUser(u2)
	r2.POST("/edit", api.Edit)
	attackBody, _ := json.Marshal(map[string]any{
		"id":              createResp.Data.ID,
		"title":           "Hacked",
		"url":             "https://evil.example",
		"itemIconGroupId": g2.ID,
	})
	w2 := httptest.NewRecorder()
	req2 := httptest.NewRequest(http.MethodPost, "/edit", bytes.NewReader(attackBody))
	req2.Header.Set("Content-Type", "application/json")
	r2.ServeHTTP(w2, req2)
	var attackResp struct {
		Code int `json:"code"`
	}
	_ = json.Unmarshal(w2.Body.Bytes(), &attackResp)
	if attackResp.Code == 0 {
		t.Fatalf("expected IDOR update to fail, got code 0")
	}

	var checkItem models.ItemIcon
	db.First(&checkItem, createResp.Data.ID)
	if checkItem.Title != "GitHub" || checkItem.UserId != u1.ID {
		t.Fatalf("user1 item was tampered: %+v", checkItem)
	}

	// 3. Aggregate endpoint GetListWithGroups returns group + items with decoded icon & scale
	w3 := httptest.NewRecorder()
	req3 := httptest.NewRequest(http.MethodPost, "/agg", strings.NewReader(`{"groupType":"website"}`))
	req3.Header.Set("Content-Type", "application/json")
	r1.ServeHTTP(w3, req3)
	var aggResp struct {
		Code int `json:"code"`
		Data struct {
			List []struct {
				ID    uint              `json:"id"`
				Title string            `json:"title"`
				Items []models.ItemIcon `json:"items"`
			} `json:"list"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w3.Body.Bytes(), &aggResp); err != nil {
		t.Fatalf("unmarshal aggResp: %v", err)
	}
	if aggResp.Code != 0 || len(aggResp.Data.List) != 1 || len(aggResp.Data.List[0].Items) != 1 {
		t.Fatalf("unexpected aggResp: %+v", aggResp)
	}
	if aggResp.Data.List[0].Items[0].Icon.Scale != 20 {
		t.Fatalf("expected scale 20 in aggResp, got %d", aggResp.Data.List[0].Items[0].Icon.Scale)
	}
}

func TestItemIconGroupDeleteGuardAndIDOR(t *testing.T) {
	db, _ := setupPanelTestEnv(t)

	u1 := models.User{Username: "guser1", Name: "G1", Status: 1, Role: 2}
	u2 := models.User{Username: "guser2", Name: "G2", Status: 1, Role: 2}
	db.Create(&u1)
	db.Create(&u2)

	g1 := models.ItemIconGroup{Title: "Only Group", UserId: u1.ID, GroupType: "website", Sort: 1}
	db.Create(&g1)

	api := ItemIconGroup{}
	r1 := newTestRouterWithUser(u1)
	r1.POST("/deletes", api.Deletes)

	// Passing duplicate IDs or extra fake IDs must still be blocked when deleting the last group
	body, _ := json.Marshal(map[string]any{"ids": []uint{g1.ID, g1.ID, 99999}})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/deletes", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	r1.ServeHTTP(w, req)
	var resp struct {
		Code int `json:"code"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.Code != 1201 {
		t.Fatalf("expected code 1201 when deleting last group, got %d (%s)", resp.Code, w.Body.String())
	}

	// IDOR group edit check
	r2 := newTestRouterWithUser(u2)
	r2.POST("/edit", api.Edit)
	editBody, _ := json.Marshal(map[string]any{"id": g1.ID, "title": "Tampered", "groupType": "website"})
	w2 := httptest.NewRecorder()
	req2 := httptest.NewRequest(http.MethodPost, "/edit", bytes.NewReader(editBody))
	req2.Header.Set("Content-Type", "application/json")
	r2.ServeHTTP(w2, req2)
	var editResp struct {
		Code int `json:"code"`
	}
	_ = json.Unmarshal(w2.Body.Bytes(), &editResp)
	if editResp.Code == 0 {
		t.Fatalf("expected IDOR group edit to fail")
	}
}

func TestIgoutuSearchPreviewDownloadReuse(t *testing.T) {
	db, _ := setupPanelTestEnv(t)

	u1 := models.User{Username: "iguser", Name: "IG", Status: 1, Role: 1}
	db.Create(&u1)

	fakePNG := append([]byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}, []byte("fakepngdata")...)
	pngCalls := 0

	ig := &IgoutuIcon{
		HTTPClient: &http.Client{
			Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				if req.URL.Host == "search.icons8.com" {
					payload := `{"success":true,"parameters":{"countAll":1},"icons":[{"id":"19598","name":"任天堂","commonName":"nintendo","category":"Logos","platform":"color","isColor":true}]}`
					return &http.Response{
						StatusCode: http.StatusOK,
						Header:     http.Header{"Content-Type": []string{"application/json"}},
						Body:       io.NopCloser(strings.NewReader(payload)),
					}, nil
				}
				if req.URL.Host == "img.icons8.com" {
					pngCalls++
					return &http.Response{
						StatusCode: http.StatusOK,
						Header:     http.Header{"Content-Type": []string{"image/png"}},
						Body:       io.NopCloser(bytes.NewReader(fakePNG)),
					}, nil
				}
				return &http.Response{StatusCode: http.StatusNotFound, Body: io.NopCloser(strings.NewReader(""))}, nil
			}),
		},
	}

	r := newTestRouterWithUser(u1)
	r.GET("/search", ig.Search)
	r.GET("/preview/:id", ig.Preview)
	r.POST("/download", ig.Download)

	// 1. Search
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/search?q=nintendo", nil))
	var sResp struct {
		Code int `json:"code"`
		Data struct {
			Total int `json:"total"`
			Items []struct {
				ID         string `json:"id"`
				Name       string `json:"name"`
				Downloaded bool   `json:"downloaded"`
			} `json:"items"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &sResp); err != nil || sResp.Code != 0 || len(sResp.Data.Items) != 1 {
		t.Fatalf("search failed: %s", w.Body.String())
	}
	if sResp.Data.Items[0].Downloaded {
		t.Fatalf("expected downloaded=false before download")
	}

	// 2. Preview twice -> second hits cache
	for i := 0; i < 2; i++ {
		wp := httptest.NewRecorder()
		r.ServeHTTP(wp, httptest.NewRequest(http.MethodGet, "/preview/19598", nil))
		if wp.Code != http.StatusOK || !bytes.Equal(wp.Body.Bytes(), fakePNG) {
			t.Fatalf("preview #%d failed: status=%d", i, wp.Code)
		}
	}
	if pngCalls != 1 {
		t.Fatalf("expected preview cache hit (1 upstream call), got %d", pngCalls)
	}

	// 3. Invalid preview ID rejected
	wBad := httptest.NewRecorder()
	r.ServeHTTP(wBad, httptest.NewRequest(http.MethodGet, "/preview/..bad!", nil))
	if wBad.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid id, got %d", wBad.Code)
	}

	// 4. Download saves to disk & DB; second call reuses
	dlBody := `{"id":"19598","name":"任天堂","commonName":"nintendo"}`
	wd1 := httptest.NewRecorder()
	req1 := httptest.NewRequest(http.MethodPost, "/download", strings.NewReader(dlBody))
	req1.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(wd1, req1)
	var dl1 struct {
		Code int `json:"code"`
		Data struct {
			ID     uint   `json:"id"`
			Src    string `json:"src"`
			Reused bool   `json:"reused"`
		} `json:"data"`
	}
	if err := json.Unmarshal(wd1.Body.Bytes(), &dl1); err != nil || dl1.Code != 0 || dl1.Data.Reused || dl1.Data.Src == "" {
		t.Fatalf("download #1 failed: %s", wd1.Body.String())
	}

	wd2 := httptest.NewRecorder()
	req2 := httptest.NewRequest(http.MethodPost, "/download", strings.NewReader(dlBody))
	req2.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(wd2, req2)
	var dl2 struct {
		Code int `json:"code"`
		Data struct {
			Reused bool `json:"reused"`
		} `json:"data"`
	}
	_ = json.Unmarshal(wd2.Body.Bytes(), &dl2)
	if dl2.Code != 0 || !dl2.Data.Reused {
		t.Fatalf("expected download #2 to reuse local file: %s", wd2.Body.String())
	}
}

func TestItemIconCrossGroupSaveSort(t *testing.T) {
	db, _ := setupPanelTestEnv(t)

	u1 := models.User{Username: "u_sort_1", Name: "U1", Status: 1, Role: 2}
	u2 := models.User{Username: "u_sort_2", Name: "U2", Status: 1, Role: 2}
	db.Create(&u1)
	db.Create(&u2)

	gA := models.ItemIconGroup{Title: "Group A", UserId: u1.ID, GroupType: "website", Sort: 1}
	gB := models.ItemIconGroup{Title: "Group B", UserId: u1.ID, GroupType: "website", Sort: 2}
	gOther := models.ItemIconGroup{Title: "U2 Group", UserId: u2.ID, GroupType: "website", Sort: 1}
	db.Create(&gA)
	db.Create(&gB)
	db.Create(&gOther)

	itemA := models.ItemIcon{Title: "Site A", Url: "https://a.example", UserId: u1.ID, ItemIconGroupId: int(gA.ID), Sort: 1}
	itemB := models.ItemIcon{Title: "Site B", Url: "https://b.example", UserId: u1.ID, ItemIconGroupId: int(gB.ID), Sort: 1}
	itemOther := models.ItemIcon{Title: "Other", Url: "https://other.example", UserId: u2.ID, ItemIconGroupId: int(gOther.ID), Sort: 1}
	db.Create(&itemA)
	db.Create(&itemB)
	db.Create(&itemOther)

	api := ItemIcon{}
	r1 := newTestRouterWithUser(u1)
	r1.POST("/saveSort", api.SaveSort)

	// 1. Cross-group drag: move itemA into Group B before itemB, also attempt sneaking u2's itemOther
	payload, _ := json.Marshal(map[string]any{
		"itemIconGroupId": gB.ID,
		"sortItems": []map[string]any{
			{"id": itemA.ID, "sort": 1},
			{"id": itemB.ID, "sort": 2},
			{"id": itemOther.ID, "sort": 3},
		},
	})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/saveSort", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	r1.ServeHTTP(w, req)
	var resp struct {
		Code int `json:"code"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.Code != 0 {
		t.Fatalf("cross-group saveSort failed: %s", w.Body.String())
	}

	var gotA, gotB, gotOther models.ItemIcon
	db.First(&gotA, itemA.ID)
	db.First(&gotB, itemB.ID)
	db.First(&gotOther, itemOther.ID)
	if gotA.ItemIconGroupId != int(gB.ID) || gotA.Sort != 1 {
		t.Fatalf("expected itemA moved to gB sort=1, got group=%d sort=%d", gotA.ItemIconGroupId, gotA.Sort)
	}
	if gotB.ItemIconGroupId != int(gB.ID) || gotB.Sort != 2 {
		t.Fatalf("expected itemB stay in gB sort=2, got group=%d sort=%d", gotB.ItemIconGroupId, gotB.Sort)
	}
	if gotOther.ItemIconGroupId != int(gOther.ID) {
		t.Fatalf("IDOR: u2's itemOther should never be moved by u1")
	}

	// 2. Reject saving into another user's group
	badPayload, _ := json.Marshal(map[string]any{
		"itemIconGroupId": gOther.ID,
		"sortItems":       []map[string]any{{"id": itemA.ID, "sort": 1}},
	})
	wBad := httptest.NewRecorder()
	reqBad := httptest.NewRequest(http.MethodPost, "/saveSort", bytes.NewReader(badPayload))
	reqBad.Header.Set("Content-Type", "application/json")
	r1.ServeHTTP(wBad, reqBad)
	var badResp struct {
		Code int `json:"code"`
	}
	_ = json.Unmarshal(wBad.Body.Bytes(), &badResp)
	if badResp.Code == 0 {
		t.Fatalf("expected error when saving sort into another user's group")
	}
}

func TestItemIconExtraLinksAndLegacyLanUrlCompat(t *testing.T) {
	db, _ := setupPanelTestEnv(t)

	u := models.User{Username: "u_links", Name: "UL", Status: 1, Role: 2}
	db.Create(&u)
	g := models.ItemIconGroup{Title: "AI", UserId: u.ID, GroupType: "website", Sort: 1}
	db.Create(&g)

	// 1. 历史数据仅含 lan_url（无 extra_links_json），读取时应自动兼容为 1 条附加链接
	legacy := models.ItemIcon{
		Title:           "LegacySite",
		Url:             "https://main.example",
		LanUrl:          "https://lan.example",
		UserId:          u.ID,
		ItemIconGroupId: int(g.ID),
		Sort:            1,
	}
	db.Create(&legacy)

	api := ItemIcon{}
	r := newTestRouterWithUser(u)
	r.POST("/edit", api.Edit)
	r.POST("/agg", api.GetListWithGroups)

	w1 := httptest.NewRecorder()
	req1 := httptest.NewRequest(http.MethodPost, "/agg", strings.NewReader(`{"groupType":"website"}`))
	req1.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w1, req1)
	var agg1 struct {
		Code int `json:"code"`
		Data struct {
			List []struct {
				Items []models.ItemIcon `json:"items"`
			} `json:"list"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w1.Body.Bytes(), &agg1); err != nil || agg1.Code != 0 {
		t.Fatalf("agg1 failed: %s", w1.Body.String())
	}
	if len(agg1.Data.List[0].Items[0].ExtraLinks) != 1 || agg1.Data.List[0].Items[0].ExtraLinks[0].Url != "https://lan.example" {
		t.Fatalf("expected legacy lanUrl migrated to extraLinks, got %+v", agg1.Data.List[0].Items[0].ExtraLinks)
	}

	// 2. 更新为多个附加链接（带简短说明）
	multiBody, _ := json.Marshal(map[string]any{
		"id":              legacy.ID,
		"title":           "LegacySite",
		"url":             "https://main.example",
		"itemIconGroupId": g.ID,
		"openMethod":      2,
		"extraLinks": []map[string]string{
			{"title": "备用线路", "url": "https://mirror.example"},
			{"title": "官方文档", "url": "https://docs.example"},
			{"title": "空项应忽略", "url": "   "},
		},
	})
	w2 := httptest.NewRecorder()
	req2 := httptest.NewRequest(http.MethodPost, "/edit", bytes.NewReader(multiBody))
	req2.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w2, req2)
	var resp2 struct {
		Code int             `json:"code"`
		Data models.ItemIcon `json:"data"`
	}
	if err := json.Unmarshal(w2.Body.Bytes(), &resp2); err != nil || resp2.Code != 0 {
		t.Fatalf("multi edit failed: %s", w2.Body.String())
	}
	if len(resp2.Data.ExtraLinks) != 2 || resp2.Data.ExtraLinks[0].Title != "备用线路" || resp2.Data.ExtraLinks[1].Url != "https://docs.example" {
		t.Fatalf("unexpected extraLinks after save: %+v", resp2.Data.ExtraLinks)
	}

	// 3. 拦截危险协议（javascript:）
	badBody, _ := json.Marshal(map[string]any{
		"id":              legacy.ID,
		"title":           "LegacySite",
		"url":             "https://main.example",
		"itemIconGroupId": g.ID,
		"extraLinks": []map[string]string{
			{"title": "XSS", "url": "javascript:alert(1)"},
		},
	})
	wBad := httptest.NewRecorder()
	reqBad := httptest.NewRequest(http.MethodPost, "/edit", bytes.NewReader(badBody))
	reqBad.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(wBad, reqBad)
	var respBad struct {
		Code int `json:"code"`
	}
	_ = json.Unmarshal(wBad.Body.Bytes(), &respBad)
	if respBad.Code == 0 {
		t.Fatalf("expected javascript: extraLink to be rejected")
	}

	// 4. 清空全部附加链接后再次读取，不应再从旧 lan_url 复活
	clearBody, _ := json.Marshal(map[string]any{
		"id":              legacy.ID,
		"title":           "LegacySite",
		"url":             "https://main.example",
		"itemIconGroupId": g.ID,
		"extraLinks":      []map[string]string{},
	})
	wClear := httptest.NewRecorder()
	reqClear := httptest.NewRequest(http.MethodPost, "/edit", bytes.NewReader(clearBody))
	reqClear.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(wClear, reqClear)

	wCheck := httptest.NewRecorder()
	reqCheck := httptest.NewRequest(http.MethodPost, "/agg", strings.NewReader(`{"groupType":"website"}`))
	reqCheck.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(wCheck, reqCheck)
	var aggClear struct {
		Code int `json:"code"`
		Data struct {
			List []struct {
				Items []models.ItemIcon `json:"items"`
			} `json:"list"`
		} `json:"data"`
	}
	_ = json.Unmarshal(wCheck.Body.Bytes(), &aggClear)
	if len(aggClear.Data.List[0].Items[0].ExtraLinks) != 0 {
		t.Fatalf("expected cleared extraLinks to stay empty, got %+v", aggClear.Data.List[0].Items[0].ExtraLinks)
	}
}

func TestIconifySearchPreviewDownload(t *testing.T) {
	db, _ := setupPanelTestEnv(t)

	u1 := models.User{Username: "u_iconify", Name: "UIconify", Status: 1, Role: 2}
	db.Create(&u1)

	monoSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="96" height="96" viewBox="0 0 24 24"><path fill="currentColor" d="M12 2L2 22h20z"/></svg>`
	unsafeSVG := `<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`
	svgCalls := 0

	ic := &IconifyIcon{
		HTTPClient: &http.Client{
			Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				if strings.HasPrefix(req.URL.Path, "/search") {
					body := `{"icons":["simple-icons:claude","logos:claude-icon"],"total":2,"collections":{"simple-icons":{"name":"Simple Icons","palette":false},"logos":{"name":"SVG Logos","palette":true}}}`
					return &http.Response{
						StatusCode: http.StatusOK,
						Header:     http.Header{"Content-Type": []string{"application/json"}},
						Body:       io.NopCloser(strings.NewReader(body)),
					}, nil
				}
				if strings.HasSuffix(req.URL.Path, "/simple-icons/claude.svg") {
					svgCalls++
					return &http.Response{
						StatusCode: http.StatusOK,
						Header:     http.Header{"Content-Type": []string{"image/svg+xml"}},
						Body:       io.NopCloser(strings.NewReader(monoSVG)),
					}, nil
				}
				if strings.HasSuffix(req.URL.Path, "/evil/xss.svg") {
					return &http.Response{
						StatusCode: http.StatusOK,
						Header:     http.Header{"Content-Type": []string{"image/svg+xml"}},
						Body:       io.NopCloser(strings.NewReader(unsafeSVG)),
					}, nil
				}
				return &http.Response{StatusCode: http.StatusNotFound, Body: io.NopCloser(strings.NewReader(""))}, nil
			}),
		},
	}

	r := newTestRouterWithUser(u1)
	r.GET("/search", ic.Search)
	r.GET("/preview/:prefix/:name", ic.Preview)
	r.POST("/download", ic.Download)

	// 1. Search
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/search?q=claude", nil))
	var sResp struct {
		Code int `json:"code"`
		Data struct {
			Total int `json:"total"`
			Items []struct {
				ID      string `json:"id"`
				Prefix  string `json:"prefix"`
				Name    string `json:"name"`
				Palette bool   `json:"palette"`
			} `json:"items"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &sResp); err != nil || sResp.Code != 0 || len(sResp.Data.Items) != 2 {
		t.Fatalf("iconify search failed: %s", w.Body.String())
	}
	if sResp.Data.Items[0].Palette || !sResp.Data.Items[1].Palette {
		t.Fatalf("unexpected palette flags: %+v", sResp.Data.Items)
	}

	// 2. Preview twice -> second hits LRU cache; CSP sandbox header present
	for i := 0; i < 2; i++ {
		wp := httptest.NewRecorder()
		r.ServeHTTP(wp, httptest.NewRequest(http.MethodGet, "/preview/simple-icons/claude", nil))
		if wp.Code != http.StatusOK || wp.Header().Get("Content-Security-Policy") != previewSVGSandboxCSP {
			t.Fatalf("iconify preview #%d failed: status=%d csp=%q", i, wp.Code, wp.Header().Get("Content-Security-Policy"))
		}
	}
	if svgCalls != 1 {
		t.Fatalf("expected 1 upstream svg fetch (cache hit), got %d", svgCalls)
	}

	// 3. Reject unsafe SVG with <script>
	wUnsafe := httptest.NewRecorder()
	r.ServeHTTP(wUnsafe, httptest.NewRequest(http.MethodGet, "/preview/evil/xss", nil))
	if wUnsafe.Code == http.StatusOK {
		t.Fatalf("expected unsafe SVG to be rejected")
	}

	// 4. Reject invalid traversal segment
	wBad := httptest.NewRecorder()
	r.ServeHTTP(wBad, httptest.NewRequest(http.MethodGet, "/preview/..bad/icon", nil))
	if wBad.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid segment, got %d", wBad.Code)
	}

	// 5. Download saves mono-tagged svg and reuses on second call
	dlBody := `{"prefix":"simple-icons","name":"claude","collection":"Simple Icons"}`
	wd1 := httptest.NewRecorder()
	req1 := httptest.NewRequest(http.MethodPost, "/download", strings.NewReader(dlBody))
	req1.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(wd1, req1)
	var dl1 struct {
		Code int `json:"code"`
		Data struct {
			Src    string `json:"src"`
			Reused bool   `json:"reused"`
		} `json:"data"`
	}
	if err := json.Unmarshal(wd1.Body.Bytes(), &dl1); err != nil || dl1.Code != 0 || dl1.Data.Reused || !strings.Contains(dl1.Data.Src, "iconify-mono--simple-icons--claude.svg") {
		t.Fatalf("iconify download #1 failed: %s", wd1.Body.String())
	}

	wd2 := httptest.NewRecorder()
	req2 := httptest.NewRequest(http.MethodPost, "/download", strings.NewReader(dlBody))
	req2.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(wd2, req2)
	var dl2 struct {
		Code int `json:"code"`
		Data struct {
			Reused bool `json:"reused"`
		} `json:"data"`
	}
	_ = json.Unmarshal(wd2.Body.Bytes(), &dl2)
	if dl2.Code != 0 || !dl2.Data.Reused {
		t.Fatalf("expected iconify download #2 to reuse local file: %s", wd2.Body.String())
	}
}

func TestSiteIconCandidatesPreviewDownload(t *testing.T) {
	db, _ := setupPanelTestEnv(t)

	u1 := models.User{Username: "u_siteicon", Name: "USiteIcon", Status: 1, Role: 2}
	db.Create(&u1)

	safeSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="64" height="64"><circle cx="32" cy="32" r="24" fill="#0F766E"/></svg>`
	unsafeSVG := `<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`
	// 最小合法 1x1 PNG 魔数头
	validPNG := []byte{
		0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A,
		0x00, 0x00, 0x00, 0x0D, 0x49, 0x48, 0x44, 0x52,
		0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
		0x08, 0x06, 0x00, 0x00, 0x00, 0x1F, 0x15, 0xC4,
		0x89, 0x00, 0x00, 0x00, 0x0A, 0x49, 0x44, 0x41,
		0x54, 0x78, 0x9C, 0x63, 0x00, 0x01, 0x00, 0x00,
		0x05, 0x00, 0x01, 0x0D, 0x0A, 0x2D, 0xB4, 0x00,
		0x00, 0x00, 0x00, 0x49, 0x45, 0x4E, 0x44, 0xAE,
		0x42, 0x60, 0x82,
	}

	thirdPartyCalledForLAN := false
	si := &SiteIcon{
		HTTPClient: &http.Client{
			Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				u := req.URL.String()
				if strings.Contains(u, "192.168.") && !strings.HasPrefix(req.URL.Host, "192.168.") {
					thirdPartyCalledForLAN = true
				}
				switch {
				case u == "https://demo.example.com/" || u == "https://demo.example.com":
					htmlDoc := `<html><head><title>Demo Site</title>` +
						`<link rel="icon" type="image/svg+xml" href="/logo.svg">` +
						`<link rel="apple-touch-icon" sizes="180x180" href="/apple.png">` +
						`<link rel="icon" href="/evil.svg">` +
						`</head><body></body></html>`
					return &http.Response{
						StatusCode: http.StatusOK,
						Header:     http.Header{"Content-Type": []string{"text/html"}},
						Body:       io.NopCloser(strings.NewReader(htmlDoc)),
					}, nil
				case u == "https://demo.example.com/logo.svg":
					return &http.Response{
						StatusCode: http.StatusOK,
						Header:     http.Header{"Content-Type": []string{"image/svg+xml"}},
						Body:       io.NopCloser(strings.NewReader(safeSVG)),
					}, nil
				case u == "https://demo.example.com/apple.png" || u == "https://demo.example.com/apple-touch-icon.png":
					// 两个 URL 返回相同 PNG 内容，验证自动去重
					return &http.Response{
						StatusCode: http.StatusOK,
						Header:     http.Header{"Content-Type": []string{"image/png"}},
						Body:       io.NopCloser(bytes.NewReader(validPNG)),
					}, nil
				case u == "https://demo.example.com/evil.svg":
					return &http.Response{
						StatusCode: http.StatusOK,
						Header:     http.Header{"Content-Type": []string{"image/svg+xml"}},
						Body:       io.NopCloser(strings.NewReader(unsafeSVG)),
					}, nil
				case strings.HasPrefix(u, "http://192.168.3.12:8080"):
					if strings.HasSuffix(u, "/favicon.ico") {
						return &http.Response{
							StatusCode: http.StatusOK,
							Header:     http.Header{"Content-Type": []string{"image/png"}},
							Body:       io.NopCloser(bytes.NewReader(validPNG)),
						}, nil
					}
					return &http.Response{StatusCode: http.StatusNotFound, Body: io.NopCloser(strings.NewReader(""))}, nil
				default:
					return &http.Response{StatusCode: http.StatusNotFound, Body: io.NopCloser(strings.NewReader(""))}, nil
				}
			}),
		},
	}

	r := newTestRouterWithUser(u1)
	r.POST("/candidates", si.Candidates)
	r.GET("/preview/:id", si.Preview)
	r.POST("/download", si.Download)

	// 1. 公网域名探测（不带协议自动补全 https://）
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/candidates", strings.NewReader(`{"url":"demo.example.com"}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	var cResp struct {
		Code int `json:"code"`
		Data struct {
			Host      string `json:"host"`
			PageTitle string `json:"pageTitle"`
			Items     []struct {
				ID         string `json:"id"`
				Ext        string `json:"ext"`
				PreviewUrl string `json:"previewUrl"`
			} `json:"items"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &cResp); err != nil || cResp.Code != 0 {
		t.Fatalf("site candidates failed: %s", w.Body.String())
	}
	if cResp.Data.PageTitle != "Demo Site" || len(cResp.Data.Items) != 2 {
		t.Fatalf("expected 2 deduplicated safe icons (svg + png), got title=%q items=%+v", cResp.Data.PageTitle, cResp.Data.Items)
	}
	if cResp.Data.Items[0].Ext != "svg" || cResp.Data.Items[1].Ext != "png" {
		t.Fatalf("expected svg ranked before png, got %+v", cResp.Data.Items)
	}

	// 2. 预览 SVG 必须携带严格 CSP sandbox；非法 ID 返回 400
	wp := httptest.NewRecorder()
	r.ServeHTTP(wp, httptest.NewRequest(http.MethodGet, "/preview/"+cResp.Data.Items[0].ID, nil))
	if wp.Code != http.StatusOK || wp.Header().Get("Content-Security-Policy") != previewSVGSandboxCSP {
		t.Fatalf("svg preview failed: status=%d csp=%q", wp.Code, wp.Header().Get("Content-Security-Policy"))
	}
	wBad := httptest.NewRecorder()
	r.ServeHTTP(wBad, httptest.NewRequest(http.MethodGet, "/preview/../../etc", nil))
	if wBad.Code != http.StatusBadRequest && wBad.Code != http.StatusNotFound {
		t.Fatalf("expected invalid id rejected, got %d", wBad.Code)
	}

	// 3. 下载落盘与二次下载复用
	dlPayload := `{"id":"` + cResp.Data.Items[1].ID + `"}`
	wd1 := httptest.NewRecorder()
	reqD1 := httptest.NewRequest(http.MethodPost, "/download", strings.NewReader(dlPayload))
	reqD1.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(wd1, reqD1)
	var dl1 struct {
		Code int `json:"code"`
		Data struct {
			Src    string `json:"src"`
			Reused bool   `json:"reused"`
		} `json:"data"`
	}
	if err := json.Unmarshal(wd1.Body.Bytes(), &dl1); err != nil || dl1.Code != 0 || dl1.Data.Reused || !strings.Contains(dl1.Data.Src, "/site-icon/") {
		t.Fatalf("site icon download #1 failed: %s", wd1.Body.String())
	}

	wd2 := httptest.NewRecorder()
	reqD2 := httptest.NewRequest(http.MethodPost, "/download", strings.NewReader(dlPayload))
	reqD2.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(wd2, reqD2)
	var dl2 struct {
		Code int `json:"code"`
		Data struct {
			Reused bool `json:"reused"`
		} `json:"data"`
	}
	_ = json.Unmarshal(wd2.Body.Bytes(), &dl2)
	if dl2.Code != 0 || !dl2.Data.Reused {
		t.Fatalf("expected site icon download #2 to reuse local file: %s", wd2.Body.String())
	}

	// 4. 内网 IP 地址绝不请求第三方公网 Favicon 源
	wLan := httptest.NewRecorder()
	reqLan := httptest.NewRequest(http.MethodPost, "/candidates", strings.NewReader(`{"url":"http://192.168.3.12:8080"}`))
	reqLan.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(wLan, reqLan)
	if thirdPartyCalledForLAN {
		t.Fatalf("expected LAN url not to leak to third-party favicon services")
	}
}

func TestItemIconSaveLargeLegacyAndCleanUnusedFields(t *testing.T) {
	db, _ := setupPanelTestEnv(t)

	u := models.User{Username: "iconuser", Name: "IconUser", Status: 1, Role: 1}
	db.Create(&u)
	g := models.ItemIconGroup{Title: "Apps", UserId: u.ID, GroupType: "website", Sort: 1}
	db.Create(&g)

	api := ItemIcon{}
	r := newTestRouterWithUser(u)
	r.POST("/edit", api.Edit)

	postEdit := func(payload map[string]any) (int, models.ItemIcon, string) {
		raw, _ := json.Marshal(payload)
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/edit", bytes.NewReader(raw))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)
		var resp struct {
			Code int             `json:"code"`
			Msg  string          `json:"msg"`
			Data models.ItemIcon `json:"data"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
			t.Fatalf("unmarshal edit resp failed: %v (%s)", err, w.Body.String())
		}
		return resp.Code, resp.Data, resp.Msg
	}

	// 1. 图片图标切换时即使旧字段残留 2000+ 字节 text 也应清理并保存成功
	code, saved, msg := postEdit(map[string]any{
		"title":           "OpenClaw",
		"url":             "https://openclaw.example.com",
		"itemIconGroupId": g.ID,
		"openMethod":      2,
		"icon": map[string]any{
			"itemType":        2,
			"src":             "/uploads/iconify/u1/iconify--thesvg-color--openclaw.svg",
			"text":            strings.Repeat("x", 2400),
			"backgroundColor": "#2a2a2a6b",
		},
	})
	if code != 0 || saved.Icon.Text != "" {
		t.Fatalf("expected image icon save ok with empty text, code=%d msg=%q textLen=%d", code, msg, len(saved.Icon.Text))
	}

	// 2. 历史 3KB 安全 data:image/svg+xml;base64 图标在不更换图标的情况下编辑保存应成功
	safeLegacySVG := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path d="M0 0h24v24H0z"/><!-- ` + strings.Repeat("a", 2400) + ` --></svg>`
	legacyDataURI := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(safeLegacySVG))
	code, savedLegacy, msg := postEdit(map[string]any{
		"title":           "LegacyDataURI",
		"url":             "https://legacy.example.com",
		"itemIconGroupId": g.ID,
		"openMethod":      2,
		"icon": map[string]any{
			"itemType":        3,
			"src":             legacyDataURI,
			"text":            "line-md:speed-twotone-loop",
			"backgroundColor": "#2a2a2a6b",
		},
	})
	if code != 0 || savedLegacy.Icon.Src != legacyDataURI {
		t.Fatalf("expected 3KB legacy data URI save ok, code=%d msg=%q", code, msg)
	}

	// 2b. 含脚本的恶意 data:image/svg+xml;base64 图标必须被拦截
	evilSVGDataURI := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`))
	code, _, msg = postEdit(map[string]any{
		"title":           "EvilSVG",
		"url":             "https://evilsvg.example.com",
		"itemIconGroupId": g.ID,
		"openMethod":      2,
		"icon": map[string]any{
			"itemType": 2,
			"src":      evilSVGDataURI,
		},
	})
	if code == 0 {
		t.Fatalf("expected malicious svg data URI rejected, got ok")
	}

	// 3. 切换为文字图标时自动清理旧残留的 3KB src
	code, savedText, msg := postEdit(map[string]any{
		"id":              savedLegacy.ID,
		"title":           "LegacyDataURI",
		"url":             "https://legacy.example.com",
		"itemIconGroupId": g.ID,
		"openMethod":      2,
		"icon": map[string]any{
			"itemType":        1,
			"src":             legacyDataURI,
			"text":            "OC",
			"backgroundColor": "#2a2a2a6b",
		},
	})
	if code != 0 || savedText.Icon.Src != "" || savedText.Icon.Text != "OC" {
		t.Fatalf("expected text icon save ok with empty src, code=%d msg=%q srcLen=%d", code, msg, len(savedText.Icon.Src))
	}

	// 4. 超过 64KB 的恶意超大配置仍需被拦截
	code, _, msg = postEdit(map[string]any{
		"title":           "TooHuge",
		"url":             "https://huge.example.com",
		"itemIconGroupId": g.ID,
		"openMethod":      2,
		"icon": map[string]any{
			"itemType": 2,
			"src":      "data:image/png;base64," + strings.Repeat("B", maxIconConfigJSONBytes+128),
		},
	})
	if code == 0 || !strings.Contains(msg, "too large") {
		t.Fatalf("expected >64KB icon rejected, code=%d msg=%q", code, msg)
	}
}

func TestIconifySearchBatchPrefetchAndPreviewCache(t *testing.T) {
	db, _ := setupPanelTestEnv(t)

	u1 := models.User{Username: "u_iconify_batch", Name: "UIconifyBatch", Status: 1, Role: 2}
	db.Create(&u1)

	var jsonCalls int32
	var svgCalls int32

	ic := &IconifyIcon{
		HTTPClient: &http.Client{
			Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				switch req.URL.Path {
				case "/search":
					body := `{"icons":["thesvg:skywork","thesvg:jimeng","thesvg-color:skywork"],"total":3,"collections":{"thesvg":{"name":"theSVG","palette":false},"thesvg-color":{"name":"theSVG Color","palette":true}}}`
					return &http.Response{
						StatusCode: http.StatusOK,
						Header:     http.Header{"Content-Type": []string{"application/json"}},
						Body:       io.NopCloser(strings.NewReader(body)),
					}, nil
				case "/thesvg.json":
					atomic.AddInt32(&jsonCalls, 1)
					if got := req.URL.Query().Get("icons"); got != "skywork,jimeng" {
						t.Errorf("unexpected thesvg batch icons query: %q", got)
					}
					body := `{"prefix":"thesvg","width":24,"height":24,"icons":{"skywork":{"body":"<path fill=\"currentColor\" d=\"M1 1h22v22H1z\"/>"},"jimeng":{"body":"<circle cx=\"12\" cy=\"12\" r=\"10\" fill=\"currentColor\"/>"}}}`
					return &http.Response{
						StatusCode: http.StatusOK,
						Header:     http.Header{"Content-Type": []string{"application/json"}},
						Body:       io.NopCloser(strings.NewReader(body)),
					}, nil
				case "/thesvg-color.json":
					atomic.AddInt32(&jsonCalls, 1)
					body := `{"prefix":"thesvg-color","width":24,"height":24,"icons":{"skywork":{"body":"<path fill=\"#4d5eff\" d=\"M1 1h22v22H1z\"/>"}}}`
					return &http.Response{
						StatusCode: http.StatusOK,
						Header:     http.Header{"Content-Type": []string{"application/json"}},
						Body:       io.NopCloser(strings.NewReader(body)),
					}, nil
				default:
					if strings.HasSuffix(req.URL.Path, ".svg") {
						atomic.AddInt32(&svgCalls, 1)
					}
					return &http.Response{StatusCode: http.StatusNotFound, Body: io.NopCloser(strings.NewReader(""))}, nil
				}
			}),
		},
	}

	r := newTestRouterWithUser(u1)
	r.GET("/search", ic.Search)
	r.GET("/preview/:prefix/:name", ic.Preview)
	r.POST("/download", ic.Download)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/search?q=skywork", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("search status=%d body=%s", w.Code, w.Body.String())
	}
	if got := atomic.LoadInt32(&jsonCalls); got != 2 {
		t.Fatalf("expected 2 batch JSON calls (grouped by prefix), got %d", got)
	}
	if got := atomic.LoadInt32(&svgCalls); got != 0 {
		t.Fatalf("expected 0 .svg upstream calls, got %d", got)
	}

	// 随后所有 Preview 应直接命中预热缓存，不产生新的上游请求
	targets := []struct {
		path    string
		contain string
	}{
		{"/preview/thesvg/skywork", `fill="currentColor"`},
		{"/preview/thesvg/jimeng", `<circle cx="12"`},
		{"/preview/thesvg-color/skywork", `fill="#4d5eff"`},
	}
	for _, tc := range targets {
		wp := httptest.NewRecorder()
		r.ServeHTTP(wp, httptest.NewRequest(http.MethodGet, tc.path, nil))
		if wp.Code != http.StatusOK || !strings.Contains(wp.Body.String(), tc.contain) {
			t.Fatalf("preview %s failed: status=%d body=%s", tc.path, wp.Code, wp.Body.String())
		}
	}

	// Download 也应直接命中缓存并按彩色/单色落盘
	wd := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/download", strings.NewReader(`{"prefix":"thesvg-color","name":"skywork","collection":"theSVG Color"}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(wd, req)
	if wd.Code != http.StatusOK || !strings.Contains(wd.Body.String(), "iconify--thesvg-color--skywork.svg") {
		t.Fatalf("download failed: status=%d body=%s", wd.Code, wd.Body.String())
	}

	if got := atomic.LoadInt32(&jsonCalls); got != 2 {
		t.Fatalf("expected cache reuse without extra JSON calls, got %d", got)
	}
	if got := atomic.LoadInt32(&svgCalls); got != 0 {
		t.Fatalf("expected 0 .svg calls after cache hit, got %d", got)
	}
}

func TestBuildIconifySVGTransformsAliasesAndSafety(t *testing.T) {
	f := func(v float64) *float64 { return &v }
	i := func(v int) *int { return &v }
	b := func(v bool) *bool { return &v }

	set := &iconifyIconSetJSON{
		Prefix: "logos",
		Width:  f(256),
		Height: f(256),
		Icons: map[string]iconifyJSONIcon{
			"google-workspace": {
				Body:   `<path fill="#4285f4" d="M0 0h512v66H0z"/>`,
				Width:  f(512),
				Height: f(66),
			},
			"copilot": {
				Body:   `<path d="M0 0h256v208H0z"/>`,
				Height: f(208),
			},
			"evil": {
				Body: `<script>alert(1)</script><path d="M0 0h10v10z"/>`,
			},
			"evil-entity": {
				Body: `<a xlink:href="&#x6a;avascript:alert(1)"><path d="M0 0h10v10z"/></a>`,
			},
			"evil-escape": {
				Body: `<path d="M0 0h10v10z"/></svg><script>alert(1)</script><svg>`,
			},
			"evil-ext-url": {
				Body: `<path fill="url(https://evil.example/a.svg#x)" d="M0 0h10v10z"/>`,
			},
			"evil-huge": {
				Body:  `<path d="M0 0h10v10z"/>`,
				Width: f(1e308),
			},
			"safe-grad": {
				Body: `<defs><linearGradient id="g1"><stop offset="0%" stop-color="#4d5eff"/><stop offset="100%" stop-color="#00ffce"/></linearGradient></defs><path fill="url(#g1)" d="M0 0h24v24H0z"/>`,
			},
		},
		Aliases: map[string]iconifyJSONAlias{
			"copilot-rot": {
				Parent: "copilot",
				Rotate: i(1),
				HFlip:  b(true),
			},
			"loop-a": {Parent: "loop-b"},
			"loop-b": {Parent: "loop-a"},
		},
		NotFound: []string{"missing-icon"},
	}

	// 1. 非正方形图标宽高比例计算应与官方一致
	wsSVG, err := buildIconifySVG(set, "google-workspace")
	if err != nil {
		t.Fatalf("build google-workspace failed: %v", err)
	}
	if !strings.Contains(string(wsSVG), `width="744.73" height="96" viewBox="0 0 512 66"`) {
		t.Fatalf("unexpected google-workspace svg: %s", string(wsSVG))
	}

	// 2. Alias 继承 + 旋转 90° + 水平翻转应交换 viewBox 宽高
	rotSVG, err := buildIconifySVG(set, "copilot-rot")
	if err != nil {
		t.Fatalf("build copilot-rot failed: %v", err)
	}
	rotStr := string(rotSVG)
	if !strings.Contains(rotStr, `width="78" height="96" viewBox="0 0 208 256"`) ||
		!strings.Contains(rotStr, `transform="translate(208 0) rotate(90) translate(256 0) scale(-1 1)"`) {
		t.Fatalf("unexpected rotated alias svg: %s", rotStr)
	}

	// 3. 循环 alias 不能死循环
	if _, err := buildIconifySVG(set, "loop-a"); !errors.Is(err, errIconifyJSONUnavailable) {
		t.Fatalf("expected errIconifyJSONUnavailable for cyclic alias, got %v", err)
	}

	// 4. not_found 返回 errIconifyNotFound
	if _, err := buildIconifySVG(set, "missing-icon"); !errors.Is(err, errIconifyNotFound) {
		t.Fatalf("expected errIconifyNotFound, got %v", err)
	}

	// 5. 恶意脚本、XML 实体混淆、结构逃逸、外部 URL 均必须被拒绝
	for _, badName := range []string{"evil", "evil-entity", "evil-escape", "evil-ext-url"} {
		if _, err := buildIconifySVG(set, badName); !errors.Is(err, errIconifyUnsafeSVG) {
			t.Fatalf("expected errIconifyUnsafeSVG for %s, got %v", badName, err)
		}
	}

	// 6. 超大坐标应被拒绝
	if _, err := buildIconifySVG(set, "evil-huge"); !errors.Is(err, errIconifyJSONUnavailable) {
		t.Fatalf("expected errIconifyJSONUnavailable for huge width, got %v", err)
	}

	// 7. 合法页内渐变 url(#g1) 应放行
	if gradSVG, err := buildIconifySVG(set, "safe-grad"); err != nil || !strings.Contains(string(gradSVG), `fill="url(#g1)"`) {
		t.Fatalf("expected safe gradient SVG allowed, err=%v svg=%s", err, string(gradSVG))
	}

	// 8. 非 xml 的 Processing Instruction（如 xml-stylesheet）必须被拒绝
	xslSVG := []byte(`<?xml version="1.0"?><?xml-stylesheet type="text/xsl" href="https://evil.example/x.xsl"?><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path d="M0 0h24v24H0z"/></svg>`)
	if isSafeIconifySVG(xslSVG) {
		t.Fatalf("expected xml-stylesheet processing instruction SVG to be rejected")
	}
}

func TestIconifyRateLimit429CooldownAndRetryAfter(t *testing.T) {
	db, _ := setupPanelTestEnv(t)

	u1 := models.User{Username: "u_iconify_429", Name: "UIconify429", Status: 1, Role: 2}
	db.Create(&u1)

	// 子场景 1：上游返回 429 (Retry-After: 30) 时不重试，触发实例级冷却，后续不同图标在冷却期内直接快速 503 且 0 上游调用
	var upstreamCalls int32
	var svgFallbackCalls int32

	ic := &IconifyIcon{
		maxAttempts: 2,
		HTTPClient: &http.Client{
			Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				atomic.AddInt32(&upstreamCalls, 1)
				if strings.HasSuffix(req.URL.Path, ".svg") {
					atomic.AddInt32(&svgFallbackCalls, 1)
				}
				return &http.Response{
					StatusCode: http.StatusTooManyRequests,
					Header: http.Header{
						"Content-Type": []string{"text/plain"},
						"Retry-After":  []string{"30"},
					},
					Body: io.NopCloser(strings.NewReader("error code: 1015")),
				}, nil
			}),
		},
	}

	r := newTestRouterWithUser(u1)
	r.GET("/preview/:prefix/:name", ic.Preview)

	w1 := httptest.NewRecorder()
	r.ServeHTTP(w1, httptest.NewRequest(http.MethodGet, "/preview/thesvg/skywork", nil))
	if w1.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 on upstream 429, got %d (%s)", w1.Code, w1.Body.String())
	}
	if w1.Header().Get("Cache-Control") != "no-store" || w1.Header().Get("Retry-After") == "" {
		t.Fatalf("expected no-store and Retry-After headers, got cache=%q retry=%q", w1.Header().Get("Cache-Control"), w1.Header().Get("Retry-After"))
	}

	// 冷却期内请求其它图标，应直接快速 503，不再打上游形成 48 并发二次风暴
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, httptest.NewRequest(http.MethodGet, "/preview/mdi/home", nil))
	if w2.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 during cooldown for second icon, got %d", w2.Code)
	}
	if got := atomic.LoadInt32(&upstreamCalls); got != 1 {
		t.Fatalf("expected exactly 1 upstream call across cooldown window, got %d", got)
	}
	if got := atomic.LoadInt32(&svgFallbackCalls); got != 0 {
		t.Fatalf("expected 0 .svg fallback calls after .json 429, got %d", got)
	}

	// 子场景 2：极短 Retry-After=1 时允许退避重试一次并恢复成功
	var retryCalls int32
	icRetry := &IconifyIcon{
		maxAttempts: 2,
		HTTPClient: &http.Client{
			Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				n := atomic.AddInt32(&retryCalls, 1)
				if n == 1 {
					return &http.Response{
						StatusCode: http.StatusTooManyRequests,
						Header:     http.Header{"Retry-After": []string{"1"}},
						Body:       io.NopCloser(strings.NewReader("busy")),
					}, nil
				}
				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     http.Header{"Content-Type": []string{"application/json"}},
					Body:       io.NopCloser(strings.NewReader(`{"prefix":"thesvg","width":24,"height":24,"icons":{"skywork":{"body":"<path fill=\"currentColor\" d=\"M1 1h22v22H1z\"/>"}}}`)),
				}, nil
			}),
		},
	}
	rRetry := newTestRouterWithUser(u1)
	rRetry.GET("/preview/:prefix/:name", icRetry.Preview)

	wr := httptest.NewRecorder()
	rRetry.ServeHTTP(wr, httptest.NewRequest(http.MethodGet, "/preview/thesvg/skywork", nil))
	if wr.Code != http.StatusOK || atomic.LoadInt32(&retryCalls) != 2 {
		t.Fatalf("expected short Retry-After retry to succeed in 2 calls, status=%d calls=%d", wr.Code, atomic.LoadInt32(&retryCalls))
	}
}

func TestIconifySingleflightLeaderCancelDoesNotPolluteFollower(t *testing.T) {
	db, _ := setupPanelTestEnv(t)

	u1 := models.User{Username: "u_iconify_cancel", Name: "UIconifyCancel", Status: 1, Role: 2}
	db.Create(&u1)

	started := make(chan struct{})
	release := make(chan struct{})
	var calls int32

	ic := &IconifyIcon{
		HTTPClient: &http.Client{
			Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				if atomic.AddInt32(&calls, 1) == 1 {
					close(started)
				}
				<-release
				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     http.Header{"Content-Type": []string{"application/json"}},
					Body:       io.NopCloser(strings.NewReader(`{"prefix":"thesvg","width":24,"height":24,"icons":{"skywork":{"body":"<path fill=\"#4d5eff\" d=\"M1 1h22v22H1z\"/>"}}}`)),
				}, nil
			}),
		},
	}

	leaderCtx, cancelLeader := context.WithCancel(context.Background())
	leaderErrCh := make(chan error, 1)
	go func() {
		_, err := ic.fetchSVG(leaderCtx, "thesvg", "skywork")
		leaderErrCh <- err
	}()

	<-started

	followerResCh := make(chan struct {
		data []byte
		err  error
	}, 1)
	go func() {
		data, err := ic.fetchSVG(context.Background(), "thesvg", "skywork")
		followerResCh <- struct {
			data []byte
			err  error
		}{data: data, err: err}
	}()

	// 等待 follower 进入等待后主动取消 leader
	time.Sleep(20 * time.Millisecond)
	cancelLeader()

	if err := <-leaderErrCh; !errors.Is(err, context.Canceled) {
		t.Fatalf("expected leader to get context.Canceled, got %v", err)
	}

	close(release)
	res := <-followerResCh
	if res.err != nil || !strings.Contains(string(res.data), "#4d5eff") {
		t.Fatalf("follower should succeed despite leader cancel, err=%v data=%s", res.err, string(res.data))
	}
	if got := atomic.LoadInt32(&calls); got != 1 {
		t.Fatalf("expected single coalesced upstream call, got %d", got)
	}
}

func TestIconifyConcurrentPreviewSharesInFlightFallback(t *testing.T) {
	db, _ := setupPanelTestEnv(t)

	u1 := models.User{Username: "u_iconify_race", Name: "UIconifyRace", Status: 1, Role: 2}
	db.Create(&u1)

	validSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="96" height="96" viewBox="0 0 24 24"><path fill="#4d5eff" d="M2 2h20v20H2z"/></svg>`
	jsonStarted := make(chan struct{})
	releaseJSON := make(chan struct{})
	var jsonOnce sync.Once
	var svgCalls int32

	ic := &IconifyIcon{
		HTTPClient: &http.Client{
			Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				if req.URL.Path == "/search" {
					body := `{"icons":["custom:demo"],"total":1,"collections":{"custom":{"name":"Custom","palette":true}}}`
					return &http.Response{
						StatusCode: http.StatusOK,
						Header:     http.Header{"Content-Type": []string{"application/json"}},
						Body:       io.NopCloser(strings.NewReader(body)),
					}, nil
				}
				if req.URL.Path == "/custom.json" {
					jsonOnce.Do(func() { close(jsonStarted) })
					<-releaseJSON
					return &http.Response{
						StatusCode: http.StatusNotFound,
						Body:       io.NopCloser(strings.NewReader("not found")),
					}, nil
				}
				if req.URL.Path == "/custom/demo.svg" {
					atomic.AddInt32(&svgCalls, 1)
					return &http.Response{
						StatusCode: http.StatusOK,
						Header:     http.Header{"Content-Type": []string{"image/svg+xml"}},
						Body:       io.NopCloser(strings.NewReader(validSVG)),
					}, nil
				}
				return &http.Response{StatusCode: http.StatusNotFound, Body: io.NopCloser(strings.NewReader(""))}, nil
			}),
		},
	}

	r := newTestRouterWithUser(u1)
	r.GET("/search", ic.Search)
	r.GET("/preview/:prefix/:name", ic.Preview)

	// 启动 Search（其预热会卡在 /custom.json 等待 releaseJSON）
	searchDone := make(chan struct{})
	go func() {
		defer close(searchDone)
		ws := httptest.NewRecorder()
		r.ServeHTTP(ws, httptest.NewRequest(http.MethodGet, "/search?q=demo", nil))
	}()

	<-jsonStarted

	// 并发发起 6 个 Preview 请求；全部搭预热 inFlight 车，待释放后降级回退到合并后的单次 .svg 请求
	const n = 6
	var readyWg sync.WaitGroup
	var doneWg sync.WaitGroup
	errs := make(chan error, n)
	for i := 0; i < n; i++ {
		readyWg.Add(1)
		doneWg.Add(1)
		go func() {
			defer doneWg.Done()
			readyWg.Done()
			wp := httptest.NewRecorder()
			r.ServeHTTP(wp, httptest.NewRequest(http.MethodGet, "/preview/custom/demo", nil))
			if wp.Code != http.StatusOK || !strings.Contains(wp.Body.String(), "#4d5eff") {
				errs <- errors.New("unexpected preview status=" + http.StatusText(wp.Code))
			}
		}()
	}

	readyWg.Wait()
	time.Sleep(15 * time.Millisecond)
	close(releaseJSON)
	doneWg.Wait()
	<-searchDone
	close(errs)

	for err := range errs {
		t.Fatal(err)
	}
	if got := atomic.LoadInt32(&svgCalls); got != 1 {
		t.Fatalf("expected 1 coalesced .svg fallback call across %d concurrent previews, got %d", n, got)
	}
}

func TestItemIconMultilineNoteSaveClearAndTruncate(t *testing.T) {
	db, _ := setupPanelTestEnv(t)

	u := models.User{Username: "u_note", Name: "UNote", Status: 1, Role: 2}
	db.Create(&u)
	g := models.ItemIconGroup{Title: "NotesGroup", UserId: u.ID, GroupType: "website", Sort: 1}
	db.Create(&g)

	api := ItemIcon{}
	r := newTestRouterWithUser(u)
	r.POST("/edit", api.Edit)
	r.POST("/agg", api.GetListWithGroups)

	multilineNote := "第一行：部署在 192.168.3.5:1001\n第二行：管理员账号 admin\n第三行：定期备份数据库"
	createBody, _ := json.Marshal(map[string]any{
		"title":           "TopIP",
		"url":             "https://topip.sbs",
		"itemIconGroupId": g.ID,
		"openMethod":      2,
		"description":     "IP 检测",
		"note":            multilineNote,
	})
	w1 := httptest.NewRecorder()
	req1 := httptest.NewRequest(http.MethodPost, "/edit", bytes.NewReader(createBody))
	req1.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w1, req1)

	var resp1 struct {
		Code int             `json:"code"`
		Data models.ItemIcon `json:"data"`
	}
	if err := json.Unmarshal(w1.Body.Bytes(), &resp1); err != nil || resp1.Code != 0 {
		t.Fatalf("create with note failed: %s", w1.Body.String())
	}
	if resp1.Data.Note != multilineNote {
		t.Fatalf("expected multiline note preserved, got %q", resp1.Data.Note)
	}

	// 聚合查询应返回独立 note 与 description
	wAgg := httptest.NewRecorder()
	reqAgg := httptest.NewRequest(http.MethodPost, "/agg", strings.NewReader(`{"groupType":"website"}`))
	reqAgg.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(wAgg, reqAgg)
	var aggResp struct {
		Code int `json:"code"`
		Data struct {
			List []struct {
				Items []models.ItemIcon `json:"items"`
			} `json:"list"`
		} `json:"data"`
	}
	if err := json.Unmarshal(wAgg.Body.Bytes(), &aggResp); err != nil || aggResp.Code != 0 {
		t.Fatalf("agg failed: %s", wAgg.Body.String())
	}
	gotItem := aggResp.Data.List[0].Items[0]
	if gotItem.Note != multilineNote || gotItem.Description != "IP 检测" {
		t.Fatalf("unexpected note/desc from agg: note=%q desc=%q", gotItem.Note, gotItem.Description)
	}

	// 编辑清空 note 应持久化为空字符串
	clearBody, _ := json.Marshal(map[string]any{
		"id":              resp1.Data.ID,
		"title":           "TopIP",
		"url":             "https://topip.sbs",
		"itemIconGroupId": g.ID,
		"openMethod":      2,
		"description":     "IP 检测",
		"note":            "",
	})
	w2 := httptest.NewRecorder()
	req2 := httptest.NewRequest(http.MethodPost, "/edit", bytes.NewReader(clearBody))
	req2.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w2, req2)
	var check models.ItemIcon
	db.First(&check, resp1.Data.ID)
	if check.Note != "" {
		t.Fatalf("expected cleared note to persist empty, got %q", check.Note)
	}

	// 超长 note 自动按 maxItemNoteRunes 截断
	longNote := strings.Repeat("备", maxItemNoteRunes+200)
	longBody, _ := json.Marshal(map[string]any{
		"id":              resp1.Data.ID,
		"title":           "TopIP",
		"url":             "https://topip.sbs",
		"itemIconGroupId": g.ID,
		"openMethod":      2,
		"note":            longNote,
	})
	w3 := httptest.NewRecorder()
	req3 := httptest.NewRequest(http.MethodPost, "/edit", bytes.NewReader(longBody))
	req3.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w3, req3)
	db.First(&check, resp1.Data.ID)
	if len([]rune(check.Note)) != maxItemNoteRunes {
		t.Fatalf("expected note truncated to %d runes, got %d", maxItemNoteRunes, len([]rune(check.Note)))
	}
}

func TestItemIconUrlTitlePersistence(t *testing.T) {
	db, _ := setupPanelTestEnv(t)
	u := models.User{Username: "u_urltitle", Name: "UUrlTitle", Status: 1, Role: 2}
	db.Create(&u)
	g := models.ItemIconGroup{UserId: u.ID, Title: "G1", GroupType: "website", Sort: 1}
	db.Create(&g)

	api := ItemIcon{}
	r := newTestRouterWithUser(u)
	r.POST("/edit", api.Edit)
	r.POST("/getListWithGroups", api.GetListWithGroups)

	// 1. 创建时保存自定义主链接简短说明
	createBody, _ := json.Marshal(map[string]any{
		"title":           "Canva",
		"url":             "https://www.canva.com",
		"urlTitle":        "  官网主站  ",
		"itemIconGroupId": g.ID,
		"openMethod":      2,
	})
	w1 := httptest.NewRecorder()
	req1 := httptest.NewRequest(http.MethodPost, "/edit", bytes.NewReader(createBody))
	req1.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w1, req1)
	var resp1 struct {
		Code int             `json:"code"`
		Data models.ItemIcon `json:"data"`
	}
	if err := json.Unmarshal(w1.Body.Bytes(), &resp1); err != nil || resp1.Code != 0 {
		t.Fatalf("create with urlTitle failed: %s", w1.Body.String())
	}
	if resp1.Data.UrlTitle != "官网主站" {
		t.Fatalf("expected trimmed urlTitle %q, got %q", "官网主站", resp1.Data.UrlTitle)
	}

	// 2. 聚合查询应返回 urlTitle
	wAgg := httptest.NewRecorder()
	reqAgg := httptest.NewRequest(http.MethodPost, "/getListWithGroups", bytes.NewReader([]byte(`{"groupType":"website"}`)))
	reqAgg.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(wAgg, reqAgg)
	var aggResp struct {
		Code int `json:"code"`
		Data struct {
			List []struct {
				Items []models.ItemIcon `json:"items"`
			} `json:"list"`
		} `json:"data"`
	}
	if err := json.Unmarshal(wAgg.Body.Bytes(), &aggResp); err != nil || aggResp.Code != 0 || len(aggResp.Data.List) != 1 || len(aggResp.Data.List[0].Items) != 1 {
		t.Fatalf("unexpected getListWithGroups resp: %s", wAgg.Body.String())
	}
	if aggResp.Data.List[0].Items[0].UrlTitle != "官网主站" {
		t.Fatalf("unexpected urlTitle from agg: %q", aggResp.Data.List[0].Items[0].UrlTitle)
	}

	// 3. 超长 urlTitle 自动截断为 maxUrlTitleRunes，清空后持久化为空
	longTitle := strings.Repeat("链", maxUrlTitleRunes+10)
	longBody, _ := json.Marshal(map[string]any{
		"id":              resp1.Data.ID,
		"title":           "Canva",
		"url":             "https://www.canva.com",
		"urlTitle":        longTitle,
		"itemIconGroupId": g.ID,
		"openMethod":      2,
	})
	w2 := httptest.NewRecorder()
	req2 := httptest.NewRequest(http.MethodPost, "/edit", bytes.NewReader(longBody))
	req2.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w2, req2)
	var check models.ItemIcon
	db.First(&check, resp1.Data.ID)
	if len([]rune(check.UrlTitle)) != maxUrlTitleRunes {
		t.Fatalf("expected urlTitle truncated to %d runes, got %d", maxUrlTitleRunes, len([]rune(check.UrlTitle)))
	}

	clearBody, _ := json.Marshal(map[string]any{
		"id":              resp1.Data.ID,
		"title":           "Canva",
		"url":             "https://www.canva.com",
		"urlTitle":        "",
		"itemIconGroupId": g.ID,
		"openMethod":      2,
	})
	w3 := httptest.NewRecorder()
	req3 := httptest.NewRequest(http.MethodPost, "/edit", bytes.NewReader(clearBody))
	req3.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w3, req3)
	db.First(&check, resp1.Data.ID)
	if check.UrlTitle != "" {
		t.Fatalf("expected cleared urlTitle to persist empty, got %q", check.UrlTitle)
	}
}

func TestUserConfigSetNoIDORAndPreservePartialFields(t *testing.T) {
	db, _ := setupPanelTestEnv(t)

	u1 := models.User{Username: "uc_u1", Name: "UC1", Status: 1, Role: 2}
	u2 := models.User{Username: "uc_u2", Name: "UC2", Status: 1, Role: 2}
	db.Create(&u1)
	db.Create(&u2)

	db.Create(&models.UserConfig{
		UserId:           u1.ID,
		PanelJson:        `{"logoText":"OriginalU1"}`,
		SearchEngineJson: `{"default":"google"}`,
	})
	db.Create(&models.UserConfig{
		UserId:           u2.ID,
		PanelJson:        `{"logoText":"VictimU2"}`,
		SearchEngineJson: `{"default":"bing"}`,
	})

	api := UserConfig{}
	r := newTestRouterWithUser(u1)
	r.POST("/set", api.Set)

	// 用户 1 试图在请求体中注入 userId = u2.ID 且只更新 panel 字段
	payload, _ := json.Marshal(map[string]any{
		"userId": u2.ID,
		"panel": map[string]any{
			"logoText": "UpdatedU1",
		},
	})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/set", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	var resp struct {
		Code int `json:"code"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil || resp.Code != 0 {
		t.Fatalf("expected userConfig set ok, got %s", w.Body.String())
	}

	// 1. 受害者 u2 的配置绝不可被篡改
	var u2Cfg models.UserConfig
	if err := db.Where("user_id = ?", u2.ID).First(&u2Cfg).Error; err != nil {
		t.Fatalf("load u2 config failed: %v", err)
	}
	if !strings.Contains(u2Cfg.PanelJson, "VictimU2") {
		t.Fatalf("IDOR detected: u2 panel config mutated to %s", u2Cfg.PanelJson)
	}

	// 2. 用户 1 的 panel 已更新，且未提交的 searchEngine 未被覆写为 "null"
	var u1Cfg models.UserConfig
	if err := db.Where("user_id = ?", u1.ID).First(&u1Cfg).Error; err != nil {
		t.Fatalf("load u1 config failed: %v", err)
	}
	if !strings.Contains(u1Cfg.PanelJson, "UpdatedU1") {
		t.Fatalf("expected u1 panel updated, got %s", u1Cfg.PanelJson)
	}
	if !strings.Contains(u1Cfg.SearchEngineJson, "google") || u1Cfg.SearchEngineJson == "null" {
		t.Fatalf("expected u1 searchEngine preserved, got %q", u1Cfg.SearchEngineJson)
	}
}

func TestItemIconSaveSortBatchAndImportOverwriteAtomic(t *testing.T) {
	db, _ := setupPanelTestEnv(t)

	u1 := models.User{Username: "batch_u1", Name: "Batch1", Status: 1, Role: 1}
	u2 := models.User{Username: "batch_u2", Name: "Batch2", Status: 1, Role: 2}
	db.Create(&u1)
	db.Create(&u2)

	g1 := models.ItemIconGroup{Title: "Group1", UserId: u1.ID, GroupType: "website", Sort: 1}
	g2 := models.ItemIconGroup{Title: "Group2", UserId: u1.ID, GroupType: "website", Sort: 2}
	gOther := models.ItemIconGroup{Title: "Other", UserId: u2.ID, GroupType: "website", Sort: 1}
	db.Create(&g1)
	db.Create(&g2)
	db.Create(&gOther)

	it1 := models.ItemIcon{Title: "A", Url: "https://a.example", UserId: u1.ID, ItemIconGroupId: int(g1.ID), Sort: 1}
	it2 := models.ItemIcon{Title: "B", Url: "https://b.example", UserId: u1.ID, ItemIconGroupId: int(g1.ID), Sort: 2}
	db.Create(&it1)
	db.Create(&it2)

	api := ItemIcon{}
	r := newTestRouterWithUser(u1)
	r.POST("/saveSortBatch", api.SaveSortBatch)
	r.POST("/importOverwrite", api.ImportOverwrite)

	// 1. 越权跨用户目标分组应直接拒绝且不修改原数据
	badBatch, _ := json.Marshal(map[string]any{
		"groups": []map[string]any{
			{"itemIconGroupId": gOther.ID, "sortItems": []map[string]any{{"id": it1.ID, "sort": 1}}},
		},
	})
	wBad := httptest.NewRecorder()
	reqBad := httptest.NewRequest(http.MethodPost, "/saveSortBatch", bytes.NewReader(badBatch))
	reqBad.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(wBad, reqBad)
	var badResp struct{ Code int }
	_ = json.Unmarshal(wBad.Body.Bytes(), &badResp)
	if badResp.Code == 0 {
		t.Fatalf("expected cross-user saveSortBatch rejected, got %s", wBad.Body.String())
	}

	// 2. 合法跨组原子排序：将 it1 移至 g2，it2 留在 g1
	okBatch, _ := json.Marshal(map[string]any{
		"groups": []map[string]any{
			{"itemIconGroupId": g2.ID, "sortItems": []map[string]any{{"id": it1.ID, "sort": 1}}},
			{"itemIconGroupId": g1.ID, "sortItems": []map[string]any{{"id": it2.ID, "sort": 1}}},
		},
	})
	wOk := httptest.NewRecorder()
	reqOk := httptest.NewRequest(http.MethodPost, "/saveSortBatch", bytes.NewReader(okBatch))
	reqOk.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(wOk, reqOk)
	var okResp struct{ Code int }
	_ = json.Unmarshal(wOk.Body.Bytes(), &okResp)
	if okResp.Code != 0 {
		t.Fatalf("expected saveSortBatch ok, got %s", wOk.Body.String())
	}
	var check1 models.ItemIcon
	db.First(&check1, it1.ID)
	if check1.ItemIconGroupId != int(g2.ID) || check1.Sort != 1 {
		t.Fatalf("expected it1 moved to g2 sort=1, got group=%d sort=%d", check1.ItemIconGroupId, check1.Sort)
	}

	// 3. 覆盖导入包含恶意 javascript: 链接时必须整批失败并完整保留旧数据
	badImport, _ := json.Marshal(map[string]any{
		"groups": []map[string]any{
			{
				"title":     "NewGroup",
				"groupType": "website",
				"sort":      1,
				"items": []map[string]any{
					{"title": "Good", "url": "https://good.example", "openMethod": 2},
					{"title": "Evil", "url": "javascript:alert(1)", "openMethod": 2},
				},
			},
		},
	})
	wBadImp := httptest.NewRecorder()
	reqBadImp := httptest.NewRequest(http.MethodPost, "/importOverwrite", bytes.NewReader(badImport))
	reqBadImp.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(wBadImp, reqBadImp)
	var badImpResp struct{ Code int }
	_ = json.Unmarshal(wBadImp.Body.Bytes(), &badImpResp)
	if badImpResp.Code == 0 {
		t.Fatalf("expected bad importOverwrite rejected")
	}
	var remainGroups int64
	db.Model(&models.ItemIconGroup{}).Where("user_id = ?", u1.ID).Count(&remainGroups)
	if remainGroups != 2 {
		t.Fatalf("expected original 2 groups preserved after failed overwrite, got %d", remainGroups)
	}

	// 4. 合法覆盖导入应单事务原子替换全部数据
	goodImport, _ := json.Marshal(map[string]any{
		"groups": []map[string]any{
			{
				"title":     "ReplacedGroup",
				"groupType": "website",
				"sort":      1,
				"items": []map[string]any{
					{"title": "Fresh", "url": "https://fresh.example", "openMethod": 2},
				},
			},
		},
	})
	wGoodImp := httptest.NewRecorder()
	reqGoodImp := httptest.NewRequest(http.MethodPost, "/importOverwrite", bytes.NewReader(goodImport))
	reqGoodImp.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(wGoodImp, reqGoodImp)
	var goodImpResp struct{ Code int }
	_ = json.Unmarshal(wGoodImp.Body.Bytes(), &goodImpResp)
	if goodImpResp.Code != 0 {
		t.Fatalf("expected good importOverwrite ok, got %s", wGoodImp.Body.String())
	}
	var newGroups []models.ItemIconGroup
	db.Where("user_id = ?", u1.ID).Find(&newGroups)
	if len(newGroups) != 1 || newGroups[0].Title != "ReplacedGroup" {
		t.Fatalf("expected exactly 1 ReplacedGroup, got %+v", newGroups)
	}
	var newItems []models.ItemIcon
	db.Where("user_id = ?", u1.ID).Find(&newItems)
	if len(newItems) != 1 || newItems[0].Title != "Fresh" {
		t.Fatalf("expected exactly 1 Fresh item, got %+v", newItems)
	}
}

func TestKeyedLockPoolConcurrentRace(t *testing.T) {
	var pool keyedLockPool[string]
	const workers = 32
	const loops = 50
	var wg sync.WaitGroup
	keys := []string{"k0", "k1", "k2", "k3"}
	counters := make([]int, len(keys))

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < loops; j++ {
				idx := (id + j) % len(keys)
				unlock := pool.Lock(keys[idx])
				counters[idx]++
				unlock()
			}
		}(i)
	}
	wg.Wait()

	total := 0
	for _, c := range counters {
		total += c
	}
	if total != workers*loops {
		t.Fatalf("expected total=%d, got %d", workers*loops, total)
	}
	// 所有锁释放后，引用计数映射应清空，零内存泄漏
	pool.mu.Lock()
	remaining := len(pool.locks)
	pool.mu.Unlock()
	if remaining != 0 {
		t.Fatalf("expected 0 leaked lock entries after release, got %d", remaining)
	}
}

func TestExportAndImportRoundTripWithSeedDB(t *testing.T) {
	seedSrcPath := filepath.Join("..", "..", "..", "seed", "database", "database.db")
	seedBytes, err := os.ReadFile(seedSrcPath)
	if err != nil {
		t.Fatalf("read seed database failed: %v", err)
	}

	// 将种子库复制到临时目录只读提取，确保绝不修改仓库中的 seed/database/database.db
	seedCopyPath := filepath.Join(t.TempDir(), "seed-copy.db")
	if err := os.WriteFile(seedCopyPath, seedBytes, 0600); err != nil {
		t.Fatalf("copy seed database failed: %v", err)
	}
	seedDB, err := gorm.Open(sqlite.Open(seedCopyPath), &gorm.Config{
		NamingStrategy: schema.NamingStrategy{SingularTable: true},
	})
	if err != nil {
		t.Fatalf("open copied seed db failed: %v", err)
	}
	t.Cleanup(func() {
		if sqlDB, err := seedDB.DB(); err == nil {
			_ = sqlDB.Close()
		}
	})

	type exportedGroup struct {
		Title       string            `json:"title"`
		Icon        string            `json:"icon"`
		Description string            `json:"description"`
		Sort        int               `json:"sort"`
		GroupType   string            `json:"groupType"`
		Items       []models.ItemIcon `json:"items"`
	}

	var seedGroups []models.ItemIconGroup
	if err := seedDB.Order("group_type DESC, sort ASC, created_at ASC").Find(&seedGroups).Error; err != nil {
		t.Fatalf("query seed groups failed: %v", err)
	}
	if len(seedGroups) == 0 {
		t.Fatalf("expected non-empty seed groups")
	}

	exported := make([]exportedGroup, 0, len(seedGroups))
	totalSeedItems := 0
	svgBase64Count := 0
	sortByType := map[string]int{}
	for _, g := range seedGroups {
		gt := normalizeGroupType(g.GroupType)
		sortByType[gt]++
		var items []models.ItemIcon
		if err := seedDB.Order("pinned DESC, sort ASC, created_at DESC").
			Where("item_icon_group_id = ?", g.ID).
			Find(&items).Error; err != nil {
			t.Fatalf("query seed items for group %d failed: %v", g.ID, err)
		}
		decodeItemIcons(items)
		for i := range items {
			items[i].ID = 0
			items[i].Sort = i + 1
			if items[i].OpenMethod == 0 {
				items[i].OpenMethod = 2
			}
			if strings.HasPrefix(strings.ToLower(strings.TrimSpace(items[i].Icon.Src)), "data:image/svg+xml;base64,") {
				svgBase64Count++
			}
		}
		totalSeedItems += len(items)
		exported = append(exported, exportedGroup{
			Title:       g.Title,
			Icon:        g.Icon,
			Description: g.Description,
			Sort:        sortByType[gt],
			GroupType:   gt,
			Items:       items,
		})
	}
	if totalSeedItems == 0 || svgBase64Count == 0 {
		t.Fatalf("expected seed db to contain items and svg base64 icon, got total=%d svgBase64=%d", totalSeedItems, svgBase64Count)
	}

	// 初始化全新隔离测试环境，模拟完整「覆盖导入 -> 读回校验 -> 追加导入 -> 边界校验」闭环
	db, _ := setupPanelTestEnv(t)
	user := models.User{Username: "io_roundtrip", Name: "IORoundTrip", Status: 1, Role: 1}
	db.Create(&user)

	iconAPI := ItemIcon{}
	groupAPI := ItemIconGroup{}
	r := newTestRouterWithUser(user)
	r.POST("/importOverwrite", iconAPI.ImportOverwrite)
	r.POST("/addMultiple", iconAPI.AddMultiple)
	r.POST("/getListWithGroups", iconAPI.GetListWithGroups)
	r.POST("/group/edit", groupAPI.Edit)

	// 1. 覆盖导入全部种子库数据（9 分组 126 条目，含 SVG base64 图标）
	overwriteBody, err := json.Marshal(map[string]any{"groups": exported})
	if err != nil {
		t.Fatalf("marshal overwrite payload failed: %v", err)
	}
	wOver := httptest.NewRecorder()
	reqOver := httptest.NewRequest(http.MethodPost, "/importOverwrite", bytes.NewReader(overwriteBody))
	reqOver.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(wOver, reqOver)

	var overResp struct {
		Code int    `json:"code"`
		Msg  string `json:"msg"`
		Data struct {
			Groups int `json:"groups"`
			Items  int `json:"items"`
		} `json:"data"`
	}
	if err := json.Unmarshal(wOver.Body.Bytes(), &overResp); err != nil || overResp.Code != 0 {
		t.Fatalf("importOverwrite seed db failed: code=%d msg=%q body=%s", overResp.Code, overResp.Msg, wOver.Body.String())
	}
	if overResp.Data.Groups != len(exported) || overResp.Data.Items != totalSeedItems {
		t.Fatalf("unexpected importOverwrite counts: got groups=%d items=%d, want groups=%d items=%d",
			overResp.Data.Groups, overResp.Data.Items, len(exported), totalSeedItems)
	}

	// 2. 通过 GetListWithGroups 按 website / webpage 读回，逐组逐条核对字段与排序 100% 还原
	restoredSvgBase64 := 0
	for _, gt := range []string{"website", "webpage"} {
		wGet := httptest.NewRecorder()
		reqGet := httptest.NewRequest(http.MethodPost, "/getListWithGroups", strings.NewReader(`{"groupType":"`+gt+`"}`))
		reqGet.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(wGet, reqGet)

		var listResp struct {
			Code int `json:"code"`
			Data struct {
				List []struct {
					models.ItemIconGroup
					Items []models.ItemIcon `json:"items"`
				} `json:"list"`
			} `json:"data"`
		}
		if err := json.Unmarshal(wGet.Body.Bytes(), &listResp); err != nil || listResp.Code != 0 {
			t.Fatalf("getListWithGroups(%s) failed: %s", gt, wGet.Body.String())
		}

		wantGroups := make([]exportedGroup, 0)
		for _, eg := range exported {
			if eg.GroupType == gt {
				wantGroups = append(wantGroups, eg)
			}
		}
		if len(listResp.Data.List) != len(wantGroups) {
			t.Fatalf("groupType=%s count mismatch: got %d want %d", gt, len(listResp.Data.List), len(wantGroups))
		}
		for gi, wg := range wantGroups {
			gotG := listResp.Data.List[gi]
			if gotG.Title != wg.Title || gotG.Description != wg.Description || gotG.GroupType != wg.GroupType {
				t.Fatalf("group #%d mismatch: got (%q,%q,%q) want (%q,%q,%q)",
					gi, gotG.Title, gotG.Description, gotG.GroupType, wg.Title, wg.Description, wg.GroupType)
			}
			if wg.Icon != "" && gotG.Icon != wg.Icon {
				t.Fatalf("group %q icon mismatch: got %q want %q", wg.Title, gotG.Icon, wg.Icon)
			}
			if len(gotG.Items) != len(wg.Items) {
				t.Fatalf("group %q item count mismatch: got %d want %d", wg.Title, len(gotG.Items), len(wg.Items))
			}
			for ii, wi := range wg.Items {
				giItem := gotG.Items[ii]
				wantIcon := wi.Icon
				wantIcon.NormalizeForSave()
				if giItem.Title != strings.TrimSpace(wi.Title) || giItem.Url != strings.TrimSpace(wi.Url) || giItem.UrlTitle != strings.TrimSpace(wi.UrlTitle) ||
					giItem.Description != strings.TrimSpace(wi.Description) || giItem.Note != wi.Note ||
					giItem.OpenMethod != wi.OpenMethod || giItem.Pinned != wi.Pinned ||
					giItem.Icon.ItemType != wantIcon.ItemType || giItem.Icon.Src != wantIcon.Src ||
					giItem.Icon.Text != wantIcon.Text || giItem.Icon.Scale != wantIcon.Scale ||
					len(giItem.ExtraLinks) != len(wi.ExtraLinks) {
					t.Fatalf("group %q item #%d mismatch:\n got=%+v\nwant=%+v", wg.Title, ii, giItem, wi)
				}
				for ei := range wi.ExtraLinks {
					if giItem.ExtraLinks[ei].Title != strings.TrimSpace(wi.ExtraLinks[ei].Title) ||
						giItem.ExtraLinks[ei].Url != strings.TrimSpace(wi.ExtraLinks[ei].Url) {
						t.Fatalf("group %q item #%d extraLink #%d mismatch: got=%+v want=%+v",
							wg.Title, ii, ei, giItem.ExtraLinks[ei], wi.ExtraLinks[ei])
					}
				}
				if strings.HasPrefix(strings.ToLower(strings.TrimSpace(giItem.Icon.Src)), "data:image/svg+xml;base64,") {
					restoredSvgBase64++
				}
			}
		}
	}
	if restoredSvgBase64 != svgBase64Count {
		t.Fatalf("svg base64 icon count mismatch after overwrite: got %d want %d", restoredSvgBase64, svgBase64Count)
	}

	// 3. 追加导入全量种子数据（按前端每批 50 条分批调用 /group/edit + /addMultiple）
	for _, eg := range exported {
		gBody, _ := json.Marshal(map[string]any{
			"title":       eg.Title,
			"icon":        eg.Icon,
			"description": eg.Description,
			"sort":        eg.Sort,
			"groupType":   eg.GroupType,
		})
		wg := httptest.NewRecorder()
		reqG := httptest.NewRequest(http.MethodPost, "/group/edit", bytes.NewReader(gBody))
		reqG.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(wg, reqG)
		var gResp struct {
			Code int                  `json:"code"`
			Data models.ItemIconGroup `json:"data"`
		}
		if err := json.Unmarshal(wg.Body.Bytes(), &gResp); err != nil || gResp.Code != 0 || gResp.Data.ID == 0 {
			t.Fatalf("append group %q failed: %s", eg.Title, wg.Body.String())
		}
		for start := 0; start < len(eg.Items); start += 50 {
			end := start + 50
			if end > len(eg.Items) {
				end = len(eg.Items)
			}
			batch := make([]models.ItemIcon, 0, end-start)
			for _, it := range eg.Items[start:end] {
				cp := it
				cp.ID = 0
				cp.ItemIconGroupId = int(gResp.Data.ID)
				batch = append(batch, cp)
			}
			bBody, _ := json.Marshal(batch)
			wb := httptest.NewRecorder()
			reqB := httptest.NewRequest(http.MethodPost, "/addMultiple", bytes.NewReader(bBody))
			reqB.Header.Set("Content-Type", "application/json")
			r.ServeHTTP(wb, reqB)
			var bResp struct {
				Code int    `json:"code"`
				Msg  string `json:"msg"`
			}
			if err := json.Unmarshal(wb.Body.Bytes(), &bResp); err != nil || bResp.Code != 0 {
				t.Fatalf("append addMultiple group %q failed: %s", eg.Title, wb.Body.String())
			}
		}
	}

	var totalGroupsAfterAppend, totalItemsAfterAppend int64
	db.Model(&models.ItemIconGroup{}).Where("user_id = ?", user.ID).Count(&totalGroupsAfterAppend)
	db.Model(&models.ItemIcon{}).Where("user_id = ?", user.ID).Count(&totalItemsAfterAppend)
	if int(totalGroupsAfterAppend) != len(exported)*2 || int(totalItemsAfterAppend) != totalSeedItems*2 {
		t.Fatalf("after append expected groups=%d items=%d, got groups=%d items=%d",
			len(exported)*2, totalSeedItems*2, totalGroupsAfterAppend, totalItemsAfterAppend)
	}

	// 4. 校验顺序回归测试：文字图标(itemType=1)残留脏 src 应先被 NormalizeForSave 清理并允许追加导入；
	//    但图片图标(itemType=2)带恶意 src 仍必须拒绝；同时校验老备份仅含 lanUrl 自动转为 ExtraLinks 且 openMethod=0 兜底为 2。
	var anyGroup models.ItemIconGroup
	db.Where("user_id = ?", user.ID).First(&anyGroup)

	dirtyTextIconBatch, _ := json.Marshal([]map[string]any{
		{
			"title":           "TextWithDirtySrc",
			"url":             "https://text-clean.example",
			"lanUrl":          "http://192.168.1.8:8080",
			"openMethod":      0,
			"itemIconGroupId": anyGroup.ID,
			"icon": map[string]any{
				"itemType": 1,
				"text":     "TX",
				"src":      "javascript:alert(1)",
			},
		},
	})
	wClean := httptest.NewRecorder()
	reqClean := httptest.NewRequest(http.MethodPost, "/addMultiple", bytes.NewReader(dirtyTextIconBatch))
	reqClean.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(wClean, reqClean)
	var cleanResp struct {
		Code int               `json:"code"`
		Msg  string            `json:"msg"`
		Data []models.ItemIcon `json:"data"`
	}
	if err := json.Unmarshal(wClean.Body.Bytes(), &cleanResp); err != nil || cleanResp.Code != 0 || len(cleanResp.Data) != 1 {
		t.Fatalf("expected text icon with stale src to normalize & succeed, got %s", wClean.Body.String())
	}
	if cleanResp.Data[0].Icon.Src != "" || cleanResp.Data[0].OpenMethod != 2 || len(cleanResp.Data[0].ExtraLinks) != 1 || cleanResp.Data[0].ExtraLinks[0].Url != "http://192.168.1.8:8080" {
		t.Fatalf("unexpected normalized item from addMultiple: %+v", cleanResp.Data[0])
	}

	evilImgBatch, _ := json.Marshal([]map[string]any{
		{
			"title":           "EvilImgIcon",
			"url":             "https://evil-img.example",
			"itemIconGroupId": anyGroup.ID,
			"icon": map[string]any{
				"itemType": 2,
				"src":      "javascript:alert(1)",
			},
		},
	})
	wEvil := httptest.NewRecorder()
	reqEvil := httptest.NewRequest(http.MethodPost, "/addMultiple", bytes.NewReader(evilImgBatch))
	reqEvil.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(wEvil, reqEvil)
	var evilResp struct {
		Code int `json:"code"`
	}
	_ = json.Unmarshal(wEvil.Body.Bytes(), &evilResp)
	if evilResp.Code == 0 {
		t.Fatalf("expected image icon with javascript: src to be rejected in addMultiple")
	}
}

func TestItemIconGroupVisibilitySharedAndPrivate(t *testing.T) {
	db, _ := setupPanelTestEnv(t)

	u := models.User{Username: "vis_owner", Name: "Owner", Status: 1, Role: 1}
	if err := db.Create(&u).Error; err != nil {
		t.Fatalf("create user failed: %v", err)
	}

	groupAPI := ItemIconGroup{}
	iconAPI := ItemIcon{}

	rLogin := newTestRouterWithUser(u)
	rLogin.POST("/group/edit", groupAPI.Edit)
	rLogin.POST("/group/getList", groupAPI.GetList)
	rLogin.POST("/icon/getListWithGroups", iconAPI.GetListWithGroups)
	rLogin.POST("/icon/getListByGroupId", iconAPI.GetListByGroupId)
	rLogin.POST("/icon/importOverwrite", iconAPI.ImportOverwrite)

	rPublic := gin.New()
	rPublic.Use(func(c *gin.Context) {
		c.Set("userInfo", u)
		c.Set(base.GIN_GET_VISIT_MODE, base.VISIT_MODE_PUBLIC)
		c.Next()
	})
	rPublic.POST("/group/getList", groupAPI.GetList)
	rPublic.POST("/icon/getListWithGroups", iconAPI.GetListWithGroups)
	rPublic.POST("/icon/getListByGroupId", iconAPI.GetListByGroupId)

	postJSON := func(r *gin.Engine, path string, payload any) []byte {
		t.Helper()
		body, _ := json.Marshal(payload)
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)
		return w.Body.Bytes()
	}

	// 1. 新建分组不传 isPrivate：默认共享 (isPrivate=false)
	var sharedCreateResp struct {
		Code int                  `json:"code"`
		Data models.ItemIconGroup `json:"data"`
	}
	raw := postJSON(rLogin, "/group/edit", map[string]any{
		"title":     "Shared Group",
		"groupType": "website",
	})
	if err := json.Unmarshal(raw, &sharedCreateResp); err != nil || sharedCreateResp.Code != 0 || sharedCreateResp.Data.ID == 0 {
		t.Fatalf("create shared group failed: %s", string(raw))
	}
	if sharedCreateResp.Data.IsPrivate {
		t.Fatalf("expected newly created group to default to shared (isPrivate=false)")
	}

	// 2. 新建私有分组 (isPrivate=true)
	var privateCreateResp struct {
		Code int                  `json:"code"`
		Data models.ItemIconGroup `json:"data"`
	}
	raw = postJSON(rLogin, "/group/edit", map[string]any{
		"title":     "Private Group",
		"groupType": "website",
		"isPrivate": true,
	})
	if err := json.Unmarshal(raw, &privateCreateResp); err != nil || privateCreateResp.Code != 0 || !privateCreateResp.Data.IsPrivate {
		t.Fatalf("create private group failed: %s", string(raw))
	}
	privateGroupID := privateCreateResp.Data.ID
	sharedGroupID := sharedCreateResp.Data.ID

	// 3. 仅改名但不传 isPrivate 时，必须保持私有状态不被误改为共享
	raw = postJSON(rLogin, "/group/edit", map[string]any{
		"id":        privateGroupID,
		"title":     "Private Group Renamed",
		"groupType": "website",
	})
	var renameResp struct {
		Code int                  `json:"code"`
		Data models.ItemIconGroup `json:"data"`
	}
	if err := json.Unmarshal(raw, &renameResp); err != nil || renameResp.Code != 0 || !renameResp.Data.IsPrivate {
		t.Fatalf("expected renaming without isPrivate to keep private=true, got %s", string(raw))
	}

	// 4. 显式切为共享(false)，再显式切回私有(true)
	raw = postJSON(rLogin, "/group/edit", map[string]any{
		"id":        privateGroupID,
		"title":     "Private Group Renamed",
		"groupType": "website",
		"isPrivate": false,
	})
	if err := json.Unmarshal(raw, &renameResp); err != nil || renameResp.Code != 0 || renameResp.Data.IsPrivate {
		t.Fatalf("expected explicit isPrivate=false to switch to shared, got %s", string(raw))
	}
	raw = postJSON(rLogin, "/group/edit", map[string]any{
		"id":        privateGroupID,
		"title":     "Private Group Renamed",
		"groupType": "website",
		"isPrivate": true,
	})
	if err := json.Unmarshal(raw, &renameResp); err != nil || renameResp.Code != 0 || !renameResp.Data.IsPrivate {
		t.Fatalf("expected explicit isPrivate=true to switch back to private, got %s", string(raw))
	}

	// 模拟老库迁移产生 is_private IS NULL 的历史共享分组
	legacyGroup := models.ItemIconGroup{Title: "Legacy Null Group", UserId: u.ID, GroupType: "website", Sort: 3}
	if err := db.Create(&legacyGroup).Error; err != nil {
		t.Fatalf("create legacy group failed: %v", err)
	}
	if err := db.Exec("UPDATE item_icon_group SET is_private = NULL WHERE id = ?", legacyGroup.ID).Error; err != nil {
		t.Fatalf("set legacy null failed: %v", err)
	}

	// 分别为共享组和私有组创建项目
	sharedItem := models.ItemIcon{Title: "Public Site", Url: "https://public.example", UserId: u.ID, ItemIconGroupId: int(sharedGroupID), Sort: 1}
	privateItem := models.ItemIcon{Title: "Secret Site", Url: "https://secret.example", UserId: u.ID, ItemIconGroupId: int(privateGroupID), Sort: 1}
	if err := db.Create(&sharedItem).Error; err != nil || db.Create(&privateItem).Error != nil {
		t.Fatalf("create test items failed")
	}

	// 5. 未登录访客模式：GetList / GetListWithGroups 只返回共享分组与 NULL 历史分组，过滤私有分组
	var groupListResp struct {
		Code int `json:"code"`
		Data struct {
			List []models.ItemIconGroup `json:"list"`
		} `json:"data"`
	}
	raw = postJSON(rPublic, "/group/getList", map[string]any{"groupType": "website"})
	if err := json.Unmarshal(raw, &groupListResp); err != nil || groupListResp.Code != 0 {
		t.Fatalf("public group getList failed: %s", string(raw))
	}
	if len(groupListResp.Data.List) != 2 {
		t.Fatalf("expected 2 public groups (shared + legacy null), got %d: %+v", len(groupListResp.Data.List), groupListResp.Data.List)
	}
	for _, g := range groupListResp.Data.List {
		if g.ID == privateGroupID {
			t.Fatalf("private group leaked in public group getList")
		}
	}

	var aggResp struct {
		Code int `json:"code"`
		Data struct {
			List []struct {
				models.ItemIconGroup
				Items []models.ItemIcon `json:"items"`
			} `json:"list"`
		} `json:"data"`
	}
	raw = postJSON(rPublic, "/icon/getListWithGroups", map[string]any{"groupType": "website"})
	if err := json.Unmarshal(raw, &aggResp); err != nil || aggResp.Code != 0 {
		t.Fatalf("public getListWithGroups failed: %s", string(raw))
	}
	if len(aggResp.Data.List) != 2 {
		t.Fatalf("expected 2 groups in public getListWithGroups, got %d", len(aggResp.Data.List))
	}
	for _, g := range aggResp.Data.List {
		if g.ID == privateGroupID {
			t.Fatalf("private group leaked in public getListWithGroups")
		}
	}

	// 6. 未登录访客直接通过 groupId 查询私有分组项目：必须返回空列表
	var byGroupResp struct {
		Code int `json:"code"`
		Data struct {
			List []models.ItemIcon `json:"list"`
		} `json:"data"`
	}
	raw = postJSON(rPublic, "/icon/getListByGroupId", map[string]any{"itemIconGroupId": privateGroupID})
	if err := json.Unmarshal(raw, &byGroupResp); err != nil || byGroupResp.Code != 0 || len(byGroupResp.Data.List) != 0 {
		t.Fatalf("expected empty list when public mode queries private groupId, got %s", string(raw))
	}
	raw = postJSON(rPublic, "/icon/getListByGroupId", map[string]any{"itemIconGroupId": sharedGroupID})
	if err := json.Unmarshal(raw, &byGroupResp); err != nil || byGroupResp.Code != 0 || len(byGroupResp.Data.List) != 1 {
		t.Fatalf("expected 1 item when public mode queries shared groupId, got %s", string(raw))
	}

	// 7. 已登录态可以看到全部 3 个分组以及私有分组里的项目
	raw = postJSON(rLogin, "/group/getList", map[string]any{"groupType": "website"})
	if err := json.Unmarshal(raw, &groupListResp); err != nil || groupListResp.Code != 0 || len(groupListResp.Data.List) != 3 {
		t.Fatalf("expected 3 groups in logged-in getList, got %s", string(raw))
	}
	raw = postJSON(rLogin, "/icon/getListByGroupId", map[string]any{"itemIconGroupId": privateGroupID})
	if err := json.Unmarshal(raw, &byGroupResp); err != nil || byGroupResp.Code != 0 || len(byGroupResp.Data.List) != 1 {
		t.Fatalf("expected 1 item when logged-in user queries private groupId, got %s", string(raw))
	}

	// 8. 覆盖导入保留 isPrivate
	raw = postJSON(rLogin, "/icon/importOverwrite", map[string]any{
		"groups": []map[string]any{
			{"title": "Imported Shared", "groupType": "website", "items": []any{}},
			{"title": "Imported Private", "groupType": "website", "isPrivate": true, "items": []any{}},
		},
	})
	var overwriteResp struct {
		Code int `json:"code"`
	}
	if err := json.Unmarshal(raw, &overwriteResp); err != nil || overwriteResp.Code != 0 {
		t.Fatalf("importOverwrite failed: %s", string(raw))
	}
	raw = postJSON(rPublic, "/group/getList", map[string]any{"groupType": "website"})
	if err := json.Unmarshal(raw, &groupListResp); err != nil || groupListResp.Code != 0 || len(groupListResp.Data.List) != 1 || groupListResp.Data.List[0].Title != "Imported Shared" {
		t.Fatalf("expected only Imported Shared visible in public mode after overwrite, got %s", string(raw))
	}
}

func TestIgoutuMonoPNGDetectionAndDownload(t *testing.T) {
	db, _ := setupPanelTestEnv(t)

	u := models.User{Username: "igmono", Name: "IGMono", Status: 1, Role: 1}
	if err := db.Create(&u).Error; err != nil {
		t.Fatalf("create user failed: %v", err)
	}

	makePNG := func(c1, c2 color.NRGBA) []byte {
		img := image.NewNRGBA(image.Rect(0, 0, 16, 16))
		for y := 2; y < 14; y++ {
			for x := 2; x < 14; x++ {
				if (x+y)%2 == 0 {
					img.SetNRGBA(x, y, c1)
				} else {
					img.SetNRGBA(x, y, c2)
				}
			}
		}
		var buf bytes.Buffer
		if err := png.Encode(&buf, img); err != nil {
			t.Fatalf("encode png failed: %v", err)
		}
		return buf.Bytes()
	}

	monoTwoTonePNG := makePNG(color.NRGBA{0, 0, 0, 255}, color.NRGBA{0, 0, 0, 80})
	colorfulPNG := makePNG(color.NRGBA{32, 160, 255, 255}, color.NRGBA{255, 196, 0, 255})

	ig := &IgoutuIcon{
		HTTPClient: &http.Client{
			Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				if req.URL.Host == "search.icons8.com" {
					payload := `{"success":true,"parameters":{"countAll":2},"icons":[{"id":"monoTwo1","name":"ipv6","commonName":"ipv6","category":"Tech","platform":"m_two_tone","isColor":true},{"id":"colorSt1","name":"ipv6","commonName":"ipv6","category":"Tech","platform":"stickers","isColor":true}]}`
					return &http.Response{
						StatusCode: http.StatusOK,
						Header:     http.Header{"Content-Type": []string{"application/json"}},
						Body:       io.NopCloser(strings.NewReader(payload)),
					}, nil
				}
				if req.URL.Host == "img.icons8.com" {
					id := req.URL.Query().Get("id")
					data := colorfulPNG
					if id == "monoTwo1" {
						data = monoTwoTonePNG
					}
					return &http.Response{
						StatusCode: http.StatusOK,
						Header:     http.Header{"Content-Type": []string{"image/png"}},
						Body:       io.NopCloser(bytes.NewReader(data)),
					}, nil
				}
				return &http.Response{StatusCode: http.StatusNotFound, Body: io.NopCloser(strings.NewReader(""))}, nil
			}),
		},
	}

	r := newTestRouterWithUser(u)
	r.GET("/search", ig.Search)
	r.POST("/download", ig.Download)

	// 1. 搜索返回 isMono：m_two_tone 虽然 isColor=true 但 isMono=true；stickers isMono=false
	ws := httptest.NewRecorder()
	r.ServeHTTP(ws, httptest.NewRequest(http.MethodGet, "/search?q=ipv6", nil))
	var sResp struct {
		Code int `json:"code"`
		Data struct {
			Items []struct {
				ID         string `json:"id"`
				IsMono     bool   `json:"isMono"`
				Downloaded bool   `json:"downloaded"`
				LocalSrc   string `json:"localSrc"`
			} `json:"items"`
		} `json:"data"`
	}
	if err := json.Unmarshal(ws.Body.Bytes(), &sResp); err != nil || sResp.Code != 0 || len(sResp.Data.Items) != 2 {
		t.Fatalf("search failed: %s", ws.Body.String())
	}
	if !sResp.Data.Items[0].IsMono || sResp.Data.Items[1].IsMono {
		t.Fatalf("unexpected isMono flags: %+v", sResp.Data.Items)
	}

	// 2. 下载双色黑 PNG -> 应落盘为 igoutu-mono-monoTwo1.png
	wdMono := httptest.NewRecorder()
	reqMono := httptest.NewRequest(http.MethodPost, "/download", strings.NewReader(`{"id":"monoTwo1","name":"ipv6","platform":"m_two_tone"}`))
	reqMono.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(wdMono, reqMono)
	var dlMono struct {
		Code int `json:"code"`
		Data struct {
			Src string `json:"src"`
		} `json:"data"`
	}
	if err := json.Unmarshal(wdMono.Body.Bytes(), &dlMono); err != nil || dlMono.Code != 0 || !strings.Contains(dlMono.Data.Src, "/igoutu-mono-monoTwo1.png") {
		t.Fatalf("expected mono png saved with igoutu-mono- prefix, got %s", wdMono.Body.String())
	}

	// 3. 下载彩色 PNG -> 应落盘为 igoutu-colorSt1.png（不带 mono 前缀）
	wdColor := httptest.NewRecorder()
	reqColor := httptest.NewRequest(http.MethodPost, "/download", strings.NewReader(`{"id":"colorSt1","name":"ipv6","platform":"stickers"}`))
	reqColor.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(wdColor, reqColor)
	var dlColor struct {
		Code int `json:"code"`
		Data struct {
			Src string `json:"src"`
		} `json:"data"`
	}
	if err := json.Unmarshal(wdColor.Body.Bytes(), &dlColor); err != nil || dlColor.Code != 0 || !strings.Contains(dlColor.Data.Src, "/igoutu-colorSt1.png") {
		t.Fatalf("expected colorful png saved with igoutu- prefix, got %s", wdColor.Body.String())
	}

	// 4. 再次搜索应准确识别 igoutu-mono-monoTwo1.png 已下载
	ws2 := httptest.NewRecorder()
	r.ServeHTTP(ws2, httptest.NewRequest(http.MethodGet, "/search?q=ipv6", nil))
	if err := json.Unmarshal(ws2.Body.Bytes(), &sResp); err != nil || sResp.Code != 0 || !sResp.Data.Items[0].Downloaded || !strings.Contains(sResp.Data.Items[0].LocalSrc, "/igoutu-mono-monoTwo1.png") {
		t.Fatalf("expected search to match downloaded mono icon, got %s", ws2.Body.String())
	}
}

func TestImportOriginalSunPanelFormatCompat(t *testing.T) {
	db, _ := setupPanelTestEnv(t)

	u := models.User{Username: "u_sunpanel_compat", Name: "SunPanelUser", Status: 1, Role: 2}
	if err := db.Create(&u).Error; err != nil {
		t.Fatalf("create user failed: %v", err)
	}

	iconAPI := ItemIcon{}
	r := newTestRouterWithUser(u)
	r.POST("/importOverwrite", iconAPI.ImportOverwrite)
	r.POST("/addMultiple", iconAPI.AddMultiple)
	r.POST("/getListWithGroups", iconAPI.GetListWithGroups)

	// 1. 模拟原版 Sun-Panel v1.5+ / v2.0 导出结构：无 groupType/icon，含 cardStyle、cardType、expandParam、lanUrl、itemType=3 残留脏 src、BuiltInApp 空 url
	sunPanelOverwriteBody, _ := json.Marshal(map[string]any{
		"groups": []map[string]any{
			{
				"title": "NAS 服务",
				"sort":  1,
				"cardStyle": map[string]any{
					"style":                   1,
					"textColor":               "#ffffff",
					"textInfoHideDescription": false,
					"textIconHideTitle":       false,
				},
				"children": []map[string]any{
					{
						"title":           "群晖 NAS",
						"sort":            1,
						"url":             "https://nas.example.com:5001",
						"lanUrl":          "http://192.168.1.10:5000",
						"description":     "原版 Sun-Panel 双链接",
						"openMethod":      2,
						"cardType":        1,
						"backgroundColor": "#2a2a2a6b",
						"icon": map[string]any{
							"itemType":        2,
							"src":             "/uploads/2024/5/1/nas.png",
							"backgroundColor": "#2a2a2a6b",
						},
					},
					{
						"title":       "GitHub",
						"sort":        2,
						"url":         "https://github.com",
						"lanUrl":      "",
						"description": "在线图标含历史残留脏 src",
						"openMethod":  1,
						"cardType":    1,
						"icon": map[string]any{
							"itemType": 3,
							"text":     "mdi:github",
							"src":      "javascript:alert(1)",
						},
					},
					{
						"title":           "系统设置",
						"sort":            3,
						"url":             "",
						"lanUrl":          "",
						"description":     "原版内置应用卡片",
						"openMethod":      1,
						"cardType":        3,
						"backgroundColor": "#2a2a2a6b",
						"expandParam": map[string]any{
							"systemAppName": "GlobalSetting",
						},
						"icon": map[string]any{
							"itemType": 3,
							"text":     "mdi:cog",
						},
					},
				},
			},
		},
	})

	wOver := httptest.NewRecorder()
	reqOver := httptest.NewRequest(http.MethodPost, "/importOverwrite", bytes.NewReader(sunPanelOverwriteBody))
	reqOver.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(wOver, reqOver)
	var overResp struct {
		Code int    `json:"code"`
		Msg  string `json:"msg"`
		Data struct {
			Groups int `json:"groups"`
			Items  int `json:"items"`
		} `json:"data"`
	}
	if err := json.Unmarshal(wOver.Body.Bytes(), &overResp); err != nil || overResp.Code != 0 || overResp.Data.Groups != 1 || overResp.Data.Items != 3 {
		t.Fatalf("sun-panel importOverwrite failed: %s", wOver.Body.String())
	}

	// 2. 读回校验：分组默认归入 website 且补齐默认图标；lanUrl 自动转为附加链接；itemType=3 脏 src 已清除
	wList := httptest.NewRecorder()
	reqList := httptest.NewRequest(http.MethodPost, "/getListWithGroups", strings.NewReader(`{"groupType":"website"}`))
	reqList.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(wList, reqList)
	var listResp struct {
		Code int `json:"code"`
		Data struct {
			List []struct {
				models.ItemIconGroup
				Items []models.ItemIcon `json:"items"`
			} `json:"list"`
		} `json:"data"`
	}
	if err := json.Unmarshal(wList.Body.Bytes(), &listResp); err != nil || listResp.Code != 0 || len(listResp.Data.List) != 1 {
		t.Fatalf("getListWithGroups failed: %s", wList.Body.String())
	}
	grp := listResp.Data.List[0]
	if grp.Title != "NAS 服务" || grp.GroupType != "website" || grp.Icon != "lucide:folder" || len(grp.Items) != 3 {
		t.Fatalf("unexpected imported group: %+v", grp)
	}
	if len(grp.Items[0].ExtraLinks) != 1 || grp.Items[0].ExtraLinks[0].Url != "http://192.168.1.10:5000" {
		t.Fatalf("expected lanUrl converted to extraLinks, got %+v", grp.Items[0].ExtraLinks)
	}
	if grp.Items[1].Icon.ItemType != 3 || grp.Items[1].Icon.Text != "mdi:github" || grp.Items[1].Icon.Src != "" {
		t.Fatalf("expected itemType=3 dirty src cleared, got %+v", grp.Items[1].Icon)
	}
	if grp.Items[2].Url != "" || grp.Items[2].Icon.ItemType != 3 || grp.Items[2].Icon.Text != "mdi:cog" {
		t.Fatalf("expected empty-url builtin card imported cleanly, got %+v", grp.Items[2])
	}

	// 3. 追加导入接口 AddMultiple 同样应清理 itemType=3 残留脏 src 并保留 text
	appendBatch, _ := json.Marshal([]map[string]any{
		{
			"title":           "OnlineIconAppend",
			"url":             "https://iconify.design",
			"openMethod":      2,
			"itemIconGroupId": grp.ID,
			"icon": map[string]any{
				"itemType": 3,
				"text":     "mdi:star",
				"src":      "javascript:alert(1)",
			},
		},
	})
	wApp := httptest.NewRecorder()
	reqApp := httptest.NewRequest(http.MethodPost, "/addMultiple", bytes.NewReader(appendBatch))
	reqApp.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(wApp, reqApp)
	var appResp struct {
		Code int               `json:"code"`
		Data []models.ItemIcon `json:"data"`
	}
	if err := json.Unmarshal(wApp.Body.Bytes(), &appResp); err != nil || appResp.Code != 0 || len(appResp.Data) != 1 {
		t.Fatalf("addMultiple online icon failed: %s", wApp.Body.String())
	}
	if appResp.Data[0].Icon.Src != "" || appResp.Data[0].Icon.Text != "mdi:star" {
		t.Fatalf("unexpected append online icon: %+v", appResp.Data[0].Icon)
	}
}
