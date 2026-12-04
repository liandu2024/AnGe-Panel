package panel

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sun-panel/global"
	"sun-panel/lib/iniConfig"
	"sun-panel/models"
	"sun-panel/models/datatype"
	"testing"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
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
	if err := db.AutoMigrate(&models.User{}, &models.ItemIconGroup{}, &models.ItemIcon{}, &models.File{}); err != nil {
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
		if wp.Code != http.StatusOK || wp.Header().Get("Content-Security-Policy") != "sandbox" {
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

	// 2. 预览 SVG 必须携带 CSP sandbox；非法 ID 返回 400
	wp := httptest.NewRecorder()
	r.ServeHTTP(wp, httptest.NewRequest(http.MethodGet, "/preview/"+cResp.Data.Items[0].ID, nil))
	if wp.Code != http.StatusOK || wp.Header().Get("Content-Security-Policy") != "sandbox" {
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

	// 2. 历史 3KB data:image/svg+xml;base64 图标在不更换图标的情况下编辑保存应成功
	legacyDataURI := "data:image/svg+xml;base64," + strings.Repeat("A", 3000)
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
