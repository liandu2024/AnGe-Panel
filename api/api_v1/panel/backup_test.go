package panel

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sun-panel/models"
	"sun-panel/models/datatype"
	"testing"
)

func makeTestPNGBytes(t *testing.T, c color.RGBA) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	for y := 0; y < 4; y++ {
		for x := 0; x < 4; x++ {
			img.Set(x, y, c)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode png failed: %v", err)
	}
	return buf.Bytes()
}

func makeMultipartZipReq(t *testing.T, urlPath string, zipBytes []byte, fields map[string]string) *http.Request {
	t.Helper()
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	for k, v := range fields {
		if err := mw.WriteField(k, v); err != nil {
			t.Fatalf("write field %s failed: %v", k, err)
		}
	}
	fw, err := mw.CreateFormFile("file", "backup.zip")
	if err != nil {
		t.Fatalf("create form file failed: %v", err)
	}
	if _, err := fw.Write(zipBytes); err != nil {
		t.Fatalf("write zip bytes failed: %v", err)
	}
	if err := mw.Close(); err != nil {
		t.Fatalf("close multipart failed: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, urlPath, &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	return req
}

func TestImportAppendPreservesOriginalSunPanelGroupOrder(t *testing.T) {
	db, _ := setupPanelTestEnv(t)

	u := models.User{Username: "u_append_order", Name: "AppendOrder", Status: 1, Role: 2}
	if err := db.Create(&u).Error; err != nil {
		t.Fatalf("create user failed: %v", err)
	}

	// 预先存在两个已有分组（sort=1, sort=2）
	gExist1 := models.ItemIconGroup{Title: "已有组A", Sort: 1, GroupType: "website", UserId: u.ID, Icon: "lucide:folder"}
	gExist2 := models.ItemIconGroup{Title: "已有组B", Sort: 2, GroupType: "website", UserId: u.ID, Icon: "lucide:folder"}
	db.Create(&gExist1)
	db.Create(&gExist2)

	iconAPI := ItemIcon{}
	r := newTestRouterWithUser(u)
	r.POST("/importAppend", iconAPI.ImportAppend)
	r.POST("/getListWithGroups", iconAPI.GetListWithGroups)

	// 模拟原 Sun-Panel 因 Promise.all 乱序导出的 3 个分组 + 同为 sort=99999 的条目
	payload, _ := json.Marshal(map[string]any{
		"groups": []map[string]any{
			{
				"title": "原分组2",
				"sort":  2,
				"children": []map[string]any{
					{"title": "条2-1", "url": "https://g2-1.example", "sort": 99999, "openMethod": 2},
					{"title": "条2-2", "url": "https://g2-2.example", "sort": 99999, "openMethod": 2},
				},
			},
			{
				"title": "原分组1",
				"sort":  1,
				"children": []map[string]any{
					{"title": "条1-1", "url": "https://g1-1.example", "sort": 99999, "openMethod": 2},
					{"title": "条1-2", "url": "https://g1-2.example", "sort": 99999, "openMethod": 2},
				},
			},
			{
				"title": "原分组3",
				"sort":  3,
				"children": []map[string]any{
					{"title": "条3-1", "url": "https://g3-1.example", "sort": 99999, "openMethod": 2},
				},
			},
		},
	})

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/importAppend", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	var resp struct {
		Code int `json:"code"`
		Data struct {
			Groups int `json:"groups"`
			Items  int `json:"items"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil || resp.Code != 0 || resp.Data.Groups != 3 || resp.Data.Items != 5 {
		t.Fatalf("importAppend failed: %s", w.Body.String())
	}

	// 读取并校验最终展示顺序：已有组A、已有组B、原分组1、原分组2、原分组3（绝不穿插，且原分组内条目顺序不反转）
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
	if err := json.Unmarshal(wList.Body.Bytes(), &listResp); err != nil || listResp.Code != 0 {
		t.Fatalf("getListWithGroups failed: %s", wList.Body.String())
	}
	wantTitles := []string{"已有组A", "已有组B", "原分组1", "原分组2", "原分组3"}
	if len(listResp.Data.List) != len(wantTitles) {
		t.Fatalf("group count mismatch: got %d want %d", len(listResp.Data.List), len(wantTitles))
	}
	for i, want := range wantTitles {
		if listResp.Data.List[i].Title != want {
			t.Fatalf("group[%d] = %q, want %q", i, listResp.Data.List[i].Title, want)
		}
	}
	if len(listResp.Data.List[2].Items) != 2 || listResp.Data.List[2].Items[0].Title != "条1-1" || listResp.Data.List[2].Items[1].Title != "条1-2" {
		t.Fatalf("expected group 原分组1 items order preserved, got %+v", listResp.Data.List[2].Items)
	}
}

func TestBackupZipExportAndCrossUserRestoreWithIconsAndBackground(t *testing.T) {
	db, uploadsDir := setupPanelTestEnv(t)

	u1 := models.User{Username: "u_zip_src", Name: "ZipSrc", Status: 1, Role: 2}
	u2 := models.User{Username: "u_zip_dst", Name: "ZipDst", Status: 1, Role: 2}
	db.Create(&u1)
	db.Create(&u2)

	// 构造真实磁盘图片（图标 PNG、单色 SVG 图标、桌面壁纸 PNG、顶部 Logo PNG、未使用壁纸 PNG）
	iconPNGBytes := makeTestPNGBytes(t, color.RGBA{R: 20, G: 120, B: 220, A: 255})
	wallPNGBytes := makeTestPNGBytes(t, color.RGBA{R: 30, G: 40, B: 60, A: 255})
	logoPNGBytes := makeTestPNGBytes(t, color.RGBA{R: 220, G: 80, B: 40, A: 255})
	extraWallBytes := makeTestPNGBytes(t, color.RGBA{R: 100, G: 180, B: 90, A: 255})
	monoSVGBytes := []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path d="M4 4h16v16H4z"/></svg>`)

	iconPath := filepath.Join(uploadsDir, "2026", "12", "6", "app-icon.png")
	monoSVGPath := filepath.Join(uploadsDir, "iconify", "u1", "iconify-mono--simple-icons--demo.svg")
	wallPath := filepath.Join(uploadsDir, "2026", "12", "6", "my-wallpaper.png")
	logoPath := filepath.Join(uploadsDir, "2026", "12", "6", "my-logo.png")
	extraWallPath := filepath.Join(uploadsDir, "2026", "12", "6", "gallery-wall.png")

	for p, data := range map[string][]byte{
		iconPath:      iconPNGBytes,
		monoSVGPath:   monoSVGBytes,
		wallPath:      wallPNGBytes,
		logoPath:      logoPNGBytes,
		extraWallPath: extraWallBytes,
	} {
		if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
			t.Fatalf("mkdir failed: %v", err)
		}
		if err := os.WriteFile(p, data, 0644); err != nil {
			t.Fatalf("write file failed: %v", err)
		}
	}

	mountPrefix := backupUploadMountPrefix(uploadsDir)
	iconPub := strings.TrimRight(mountPrefix, "/") + "/2026/12/6/app-icon.png"
	monoSVGPub := strings.TrimRight(mountPrefix, "/") + "/iconify/u1/iconify-mono--simple-icons--demo.svg"
	wallPub := strings.TrimRight(mountPrefix, "/") + "/2026/12/6/my-wallpaper.png"
	logoPub := strings.TrimRight(mountPrefix, "/") + "/2026/12/6/my-logo.png"

	// 写入 u1 的文件库记录
	db.Create(&models.File{UserId: u1.ID, Src: iconPath, FileName: "app-icon.png", Ext: ".png", FileType: "icon"})
	db.Create(&models.File{UserId: u1.ID, Src: monoSVGPath, FileName: "iconify-mono--simple-icons--demo.svg", Ext: ".svg", FileType: "icon"})
	db.Create(&models.File{UserId: u1.ID, Src: wallPath, FileName: "my-wallpaper.png", Ext: ".png", FileType: "wallpaper"})
	db.Create(&models.File{UserId: u1.ID, Src: logoPath, FileName: "my-logo.png", Ext: ".png", FileType: "icon"})
	db.Create(&models.File{UserId: u1.ID, Src: extraWallPath, FileName: "gallery-wall.png", Ext: ".png", FileType: "wallpaper"})

	// 写入 u1 的网站与网页分组、条目
	gWeb := models.ItemIconGroup{Title: "NAS 工具", Sort: 1, GroupType: "website", Icon: "lucide:server", IsPrivate: true, UserId: u1.ID}
	gPage := models.ItemIconGroup{Title: "常用文档", Sort: 1, GroupType: "webpage", Icon: "lucide:bookmark", UserId: u1.ID}
	db.Create(&gWeb)
	db.Create(&gPage)

	iconJSON1, _ := json.Marshal(datatype.ItemIconIconInfo{ItemType: 2, Src: iconPub})
	iconJSON2, _ := json.Marshal(datatype.ItemIconIconInfo{ItemType: 2, Src: monoSVGPub})
	extraLinksJSON, _ := json.Marshal([]datatype.ItemExtraLink{{Title: "内网", Url: "http://192.168.1.10:5000"}})

	db.Create(&models.ItemIcon{
		Title:           "群晖",
		Url:             "https://nas.example.com",
		LanUrl:          "http://192.168.1.10:5000",
		ExtraLinksJson:  string(extraLinksJSON),
		IconJson:        string(iconJSON1),
		OpenMethod:      2,
		Sort:            1,
		Pinned:          true,
		ItemIconGroupId: int(gWeb.ID),
		UserId:          u1.ID,
	})
	db.Create(&models.ItemIcon{
		Title:           "MonoIcon",
		Url:             "https://mono.example.com",
		IconJson:        string(iconJSON2),
		OpenMethod:      2,
		Sort:            2,
		ItemIconGroupId: int(gWeb.ID),
		UserId:          u1.ID,
	})
	db.Create(&models.ItemIcon{
		Title:           "Go 文档",
		Url:             "https://go.dev/doc",
		IconJson:        string(iconJSON1),
		OpenMethod:      2,
		Sort:            1,
		ItemIconGroupId: int(gPage.ID),
		UserId:          u1.ID,
	})

	// 写入 u1 的面板背景、Logo 与样式配置
	panelCfgJSON, _ := json.Marshal(map[string]any{
		"backgroundImageSrc": wallPub,
		"logoImageSrc":       logoPub,
		"backgroundBlur":     12,
		"globalRadiusPx":     18,
		"logoText":           "MyPanel",
	})
	searchCfgJSON, _ := json.Marshal(map[string]any{"default": "google"})
	db.Create(&models.UserConfig{
		UserId:           u1.ID,
		PanelJson:        string(panelCfgJSON),
		SearchEngineJson: string(searchCfgJSON),
	})

	iconAPI := ItemIcon{}
	r1 := newTestRouterWithUser(u1)
	r1.POST("/backup/export", iconAPI.ExportBackupZip)

	// 1. 导出 u1 的 ZIP 完整备份包
	wExp := httptest.NewRecorder()
	reqExp := httptest.NewRequest(http.MethodPost, "/backup/export?appVersion=2.24", nil)
	r1.ServeHTTP(wExp, reqExp)
	if wExp.Code != http.StatusOK || !strings.Contains(wExp.Header().Get("Content-Type"), "application/zip") {
		t.Fatalf("export zip failed: status=%d ct=%q body=%s", wExp.Code, wExp.Header().Get("Content-Type"), wExp.Body.String())
	}
	zipBytes := wExp.Body.Bytes()

	// 校验 ZIP 内部包含 backup.json 与全部 5 个本地图片
	zr, err := zip.NewReader(bytes.NewReader(zipBytes), int64(len(zipBytes)))
	if err != nil {
		t.Fatalf("open exported zip failed: %v", err)
	}
	entries := map[string]bool{}
	for _, f := range zr.File {
		entries[f.Name] = true
	}
	if !entries["backup.json"] || len(entries) != 6 {
		t.Fatalf("expected backup.json + 5 image assets in zip, got %v", entries)
	}

	// 2. 将 ZIP 覆盖导入到全新用户 u2，验证图标、壁纸、样式、分组 100% 还原且路径隔离
	r2 := newTestRouterWithUser(u2)
	r2.POST("/backup/import", iconAPI.ImportBackupZip)
	r2.POST("/getListWithGroups", iconAPI.GetListWithGroups)

	wImp := httptest.NewRecorder()
	reqImp := makeMultipartZipReq(t, "/backup/import", zipBytes, map[string]string{
		"mode":        "overwrite",
		"importIcons": "true",
		"importStyle": "true",
	})
	r2.ServeHTTP(wImp, reqImp)
	var impResp struct {
		Code int    `json:"code"`
		Msg  string `json:"msg"`
		Data struct {
			Groups        int  `json:"groups"`
			Items         int  `json:"items"`
			Files         int  `json:"files"`
			StyleRestored bool `json:"styleRestored"`
		} `json:"data"`
	}
	if err := json.Unmarshal(wImp.Body.Bytes(), &impResp); err != nil || impResp.Code != 0 {
		t.Fatalf("import zip failed: %s", wImp.Body.String())
	}
	if impResp.Data.Groups != 2 || impResp.Data.Items != 3 || impResp.Data.Files != 5 || !impResp.Data.StyleRestored {
		t.Fatalf("unexpected import zip stats: %+v", impResp.Data)
	}

	// 验证 u2 的 website 分组与图标重写（含单色前缀保留 + 文件真实存在且字节一致）
	wGetWeb := httptest.NewRecorder()
	reqGetWeb := httptest.NewRequest(http.MethodPost, "/getListWithGroups", strings.NewReader(`{"groupType":"website"}`))
	reqGetWeb.Header.Set("Content-Type", "application/json")
	r2.ServeHTTP(wGetWeb, reqGetWeb)
	var webList struct {
		Code int `json:"code"`
		Data struct {
			List []struct {
				models.ItemIconGroup
				Items []models.ItemIcon `json:"items"`
			} `json:"list"`
		} `json:"data"`
	}
	if err := json.Unmarshal(wGetWeb.Body.Bytes(), &webList); err != nil || webList.Code != 0 || len(webList.Data.List) != 1 {
		t.Fatalf("u2 website groups mismatch: %s", wGetWeb.Body.String())
	}
	gotGroup := webList.Data.List[0]
	if gotGroup.Title != "NAS 工具" || !gotGroup.IsPrivate || len(gotGroup.Items) != 2 {
		t.Fatalf("unexpected restored website group: %+v", gotGroup)
	}
	restoredIconSrc := gotGroup.Items[0].Icon.Src
	restoredMonoSrc := gotGroup.Items[1].Icon.Src
	if !strings.Contains(restoredIconSrc, "/backup/u2/") || !strings.Contains(restoredMonoSrc, "/iconify-mono--simple-icons--demo.svg") {
		t.Fatalf("unexpected rewritten icon srcs: icon=%q mono=%q", restoredIconSrc, restoredMonoSrc)
	}
	if disk, _, _, ok := resolveLocalUploadFile(uploadsDir, restoredIconSrc); !ok {
		t.Fatalf("restored icon file missing on disk: %q", restoredIconSrc)
	} else if gotBytes, _ := os.ReadFile(disk); !bytes.Equal(gotBytes, iconPNGBytes) {
		t.Fatalf("restored icon bytes mismatch")
	}

	// 验证 u2 的背景壁纸、Logo、样式与搜索引擎已完整还原
	var u2Cfg models.UserConfig
	if err := db.Where("user_id = ?", u2.ID).First(&u2Cfg).Error; err != nil {
		t.Fatalf("u2 user_config not restored: %v", err)
	}
	var u2Panel map[string]any
	if err := json.Unmarshal([]byte(u2Cfg.PanelJson), &u2Panel); err != nil {
		t.Fatalf("unmarshal u2 panel_json failed: %v", err)
	}
	restoredBg, _ := u2Panel["backgroundImageSrc"].(string)
	restoredLogo, _ := u2Panel["logoImageSrc"].(string)
	if !strings.Contains(restoredBg, "/backup/u2/") || !strings.Contains(restoredLogo, "/backup/u2/") {
		t.Fatalf("expected background/logo rewritten to u2 backup path: bg=%q logo=%q", restoredBg, restoredLogo)
	}
	if diskBg, _, _, ok := resolveLocalUploadFile(uploadsDir, restoredBg); !ok {
		t.Fatalf("restored wallpaper missing on disk: %q", restoredBg)
	} else if gotBytes, _ := os.ReadFile(diskBg); !bytes.Equal(gotBytes, wallPNGBytes) {
		t.Fatalf("restored wallpaper bytes mismatch")
	}
	if u2Panel["backgroundBlur"] != float64(12) || u2Panel["globalRadiusPx"] != float64(18) || u2Panel["logoText"] != "MyPanel" {
		t.Fatalf("unexpected restored panel styles: %+v", u2Panel)
	}
	if !strings.Contains(u2Cfg.SearchEngineJson, "google") {
		t.Fatalf("expected search engine restored, got %q", u2Cfg.SearchEngineJson)
	}

	// 验证 u2 的 file 表包含 5 个素材且重复导入不产生重复文件记录
	var u2Files []models.File
	db.Where("user_id = ?", u2.ID).Find(&u2Files)
	if len(u2Files) != 5 {
		t.Fatalf("expected 5 file records for u2, got %d", len(u2Files))
	}

	// 3. 再次以追加模式导入同一 ZIP（不覆盖样式）：已有完整域名站点应全部自动跳过，不产生重复分组与重复文件记录
	wApp := httptest.NewRecorder()
	reqApp := makeMultipartZipReq(t, "/backup/import", zipBytes, map[string]string{
		"mode":        "append",
		"importIcons": "true",
		"importStyle": "false",
	})
	r2.ServeHTTP(wApp, reqApp)
	var impAppResp struct {
		Code int `json:"code"`
		Data struct {
			Groups        int  `json:"groups"`
			Items         int  `json:"items"`
			SkippedItems  int  `json:"skippedItems"`
			Files         int  `json:"files"`
			StyleRestored bool `json:"styleRestored"`
		} `json:"data"`
	}
	if err := json.Unmarshal(wApp.Body.Bytes(), &impAppResp); err != nil || impAppResp.Code != 0 || impAppResp.Data.StyleRestored {
		t.Fatalf("append zip failed: %s", wApp.Body.String())
	}
	if impAppResp.Data.Items != 0 || impAppResp.Data.Groups != 0 || impAppResp.Data.SkippedItems != 3 {
		t.Fatalf("expected all 3 existing domain items skipped on duplicate append zip, got %+v", impAppResp.Data)
	}
	var u2FileCountAfter int64
	db.Model(&models.File{}).Where("user_id = ?", u2.ID).Count(&u2FileCountAfter)
	if u2FileCountAfter != 5 {
		t.Fatalf("expected deduplicated 5 file records after re-import, got %d", u2FileCountAfter)
	}
	var u2WebGroups []models.ItemIconGroup
	db.Order("sort ASC").Where("user_id = ? AND group_type = ?", u2.ID, "website").Find(&u2WebGroups)
	if len(u2WebGroups) != 1 {
		t.Fatalf("expected no duplicate group created when all items skipped, got %+v", u2WebGroups)
	}
}

func TestImportAppendSkipsExistingByFullDomain(t *testing.T) {
	db, _ := setupPanelTestEnv(t)

	u := models.User{Username: "u_domain_dedup", Name: "DomainDedup", Status: 1, Role: 2}
	if err := db.Create(&u).Error; err != nil {
		t.Fatalf("create user failed: %v", err)
	}

	gExist := models.ItemIconGroup{Title: "常用工具", Sort: 1, GroupType: "website", UserId: u.ID, Icon: "lucide:folder"}
	db.Create(&gExist)
	db.Create(&models.ItemIcon{
		Title:           "Google",
		Url:             "https://www.google.com",
		OpenMethod:      2,
		Sort:            1,
		ItemIconGroupId: int(gExist.ID),
		UserId:          u.ID,
	})
	db.Create(&models.ItemIcon{
		Title:           "AnGe Panel",
		Url:             "http://192.168.3.21:3005/",
		OpenMethod:      2,
		Sort:            2,
		ItemIconGroupId: int(gExist.ID),
		UserId:          u.ID,
	})

	iconAPI := ItemIcon{}
	r := newTestRouterWithUser(u)
	r.POST("/importAppend", iconAPI.ImportAppend)

	payload, _ := json.Marshal(map[string]any{
		"groups": []map[string]any{
			{
				// 同名分组：重复域名跳过，新域名直接合并进已有「常用工具」末尾
				"title": "常用工具",
				"sort":  1,
				"children": []map[string]any{
					{"title": "Google Slash", "url": "https://www.google.com/", "openMethod": 2},
					{"title": "Google Path", "url": "https://www.google.com/adasdasfdsadf?q=1#top", "openMethod": 2},
					{"title": "Google HTTP80", "url": "http://WWW.GOOGLE.COM:80/foo", "openMethod": 2},
					{"title": "Google HTTPS443", "url": "https://www.google.com:443/bar", "openMethod": 2},
					{"title": "Gmail", "url": "https://mail.google.com/mail", "openMethod": 2},
					{"title": "Same LAN Port", "url": "http://192.168.3.21:3005/settings", "openMethod": 2},
					{"title": "Diff LAN Port", "url": "http://192.168.3.21:8080/", "openMethod": 2},
				},
			},
			{
				// 全部命中的分组：不应创建空组
				"title": "全重复分组",
				"sort":  2,
				"children": []map[string]any{
					{"title": "Google Again", "url": "https://www.google.com/another", "openMethod": 2},
				},
			},
			{
				// 新分组含批内同完整域名重复：只保留第一条
				"title": "代码平台",
				"sort":  3,
				"children": []map[string]any{
					{"title": "GitHub A", "url": "https://github.com/a", "openMethod": 2},
					{"title": "GitHub B", "url": "https://github.com/b/c", "openMethod": 2},
				},
			},
		},
	})

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/importAppend", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	var resp struct {
		Code int `json:"code"`
		Data struct {
			Groups       int `json:"groups"`
			Items        int `json:"items"`
			SkippedItems int `json:"skippedItems"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil || resp.Code != 0 {
		t.Fatalf("importAppend failed: %s", w.Body.String())
	}
	// 新增 3 条（mail.google.com、192.168.3.21:8080、github.com），跳过 7 条
	if resp.Data.Items != 3 || resp.Data.SkippedItems != 7 || resp.Data.Groups != 2 {
		t.Fatalf("unexpected dedup stats: %+v (want items=3, skipped=7, groups=2)", resp.Data)
	}

	var groups []models.ItemIconGroup
	db.Order("sort ASC").Where("user_id = ?", u.ID).Find(&groups)
	if len(groups) != 2 || groups[0].Title != "常用工具" || groups[1].Title != "代码平台" {
		t.Fatalf("expected 2 groups [常用工具, 代码平台], got %+v", groups)
	}

	var existItems []models.ItemIcon
	db.Order("sort ASC").Where("item_icon_group_id = ?", groups[0].ID).Find(&existItems)
	if len(existItems) != 4 || existItems[2].Title != "Gmail" || existItems[3].Title != "Diff LAN Port" {
		t.Fatalf("expected existing group to receive merged non-duplicate items, got %+v", existItems)
	}

	var codeItems []models.ItemIcon
	db.Order("sort ASC").Where("item_icon_group_id = ?", groups[1].ID).Find(&codeItems)
	if len(codeItems) != 1 || codeItems[0].Title != "GitHub A" {
		t.Fatalf("expected batch-level domain dedup to keep first GitHub item only, got %+v", codeItems)
	}
}

func buildCustomTestZip(t *testing.T, files map[string][]byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, data := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatalf("zip create %s failed: %v", name, err)
		}
		if _, err := io.Copy(w, bytes.NewReader(data)); err != nil {
			t.Fatalf("zip write %s failed: %v", name, err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("zip close failed: %v", err)
	}
	return buf.Bytes()
}

func TestBackupZipImportSecurityRejections(t *testing.T) {
	db, _ := setupPanelTestEnv(t)

	u := models.User{Username: "u_zip_sec", Name: "ZipSec", Status: 1, Role: 2}
	db.Create(&u)

	iconAPI := ItemIcon{}
	r := newTestRouterWithUser(u)
	r.POST("/backup/import", iconAPI.ImportBackupZip)

	validManifest := `{"version":2,"format":"ange-panel-backup","appName":"Sun-Panel-Config","icons":[{"title":"T","sort":1,"children":[]}]}`

	cases := []struct {
		name  string
		files map[string][]byte
	}{
		{
			name: "zip slip traversal",
			files: map[string][]byte{
				"backup.json":    []byte(validManifest),
				"../escaped.png": makeTestPNGBytes(t, color.RGBA{R: 1, G: 2, B: 3, A: 255}),
			},
		},
		{
			name: "disallowed shell extension",
			files: map[string][]byte{
				"backup.json":      []byte(validManifest),
				"uploads/pwned.sh": []byte("#!/bin/sh\necho hi"),
			},
		},
		{
			name: "malicious script inside svg",
			files: map[string][]byte{
				"backup.json":      []byte(validManifest),
				"uploads/evil.svg": []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`),
			},
		},
		{
			name: "javascript url in backgroundImageSrc",
			files: map[string][]byte{
				"backup.json": []byte(`{"version":2,"format":"ange-panel-backup","appName":"Sun-Panel-Config","icons":[{"title":"T","sort":1,"children":[]}],"userConfig":{"panel":{"backgroundImageSrc":"javascript:alert(1)"}}}`),
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			zb := buildCustomTestZip(t, tc.files)
			w := httptest.NewRecorder()
			req := makeMultipartZipReq(t, "/backup/import", zb, map[string]string{
				"mode":        "overwrite",
				"importIcons": "true",
				"importStyle": "true",
			})
			r.ServeHTTP(w, req)
			var resp struct {
				Code int `json:"code"`
			}
			_ = json.Unmarshal(w.Body.Bytes(), &resp)
			if resp.Code == 0 {
				t.Fatalf("expected %s rejected, got %s", tc.name, w.Body.String())
			}
		})
	}
}
