package panel

import (
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"regexp"
	"strings"
	"sun-panel/api/api_v1/common/apiData/commonApiStructs"
	"sun-panel/api/api_v1/common/apiData/panelApiStructs"
	"sun-panel/api/api_v1/common/apiReturn"
	"sun-panel/api/api_v1/common/base"
	"sun-panel/global"
	"sun-panel/lib/siteFavicon"
	"sun-panel/models"
	"sun-panel/models/datatype"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"gorm.io/gorm"
)

type ItemIcon struct {
}

const (
	maxBatchAddIcons       = 100
	maxIconConfigJSONBytes = 64*1024 - 1
	maxItemNoteRunes       = 4000
)

var (
	reToutiaoArticle = regexp.MustCompile(`/article/(\d+)`)
	reToutiaoShortA  = regexp.MustCompile(`/a(\d+)`)
	reWhitespace     = regexp.MustCompile(`\s+`)
)

func truncateRunes(s string, maxRunes int) string {
	r := []rune(s)
	if len(r) <= maxRunes {
		return s
	}
	return string(r[:maxRunes])
}

// isSafeNavigationURL 仅允许空值、http://、https:// 或站内相对路径 /，拒绝 javascript:/data:/vbscript:
func isSafeNavigationURL(raw string) bool {
	s := strings.TrimSpace(raw)
	if s == "" {
		return true
	}
	// 去除首尾及中间 ASCII 控制字符防止编码绕过
	cleaned := strings.Map(func(r rune) rune {
		if r <= 0x20 {
			return -1
		}
		return r
	}, s)
	if strings.HasPrefix(cleaned, "/") && !strings.HasPrefix(cleaned, "//") {
		return true
	}
	u, err := url.Parse(cleaned)
	if err != nil {
		return false
	}
	scheme := strings.ToLower(u.Scheme)
	return (scheme == "http" || scheme == "https") && u.Host != ""
}

func normalizeAndSerializeExtraLinks(item *models.ItemIcon) error {
	if item == nil {
		return nil
	}
	// 兼容旧客户端或旧备份：仅提交 lanUrl 而未提交 extraLinks 时自动转为一条附加链接
	rawLinks := item.ExtraLinks
	if rawLinks == nil && strings.TrimSpace(item.LanUrl) != "" {
		rawLinks = []datatype.ItemExtraLink{
			{Title: "内网链接", Url: strings.TrimSpace(item.LanUrl)},
		}
	}

	cleaned := make([]datatype.ItemExtraLink, 0, len(rawLinks))
	for _, lk := range rawLinks {
		u := strings.TrimSpace(lk.Url)
		if u == "" {
			continue
		}
		if !isSafeNavigationURL(u) {
			return fmt.Errorf("URL scheme must be http or https")
		}
		if len(cleaned) >= datatype.MaxItemExtraLink {
			return fmt.Errorf("Too many extra links (max %d)", datatype.MaxItemExtraLink)
		}
		cleaned = append(cleaned, datatype.ItemExtraLink{
			Title: truncateRunes(strings.TrimSpace(lk.Title), 30),
			Url:   truncateRunes(u, 1000),
		})
	}

	item.ExtraLinks = cleaned
	if len(cleaned) > 0 {
		item.LanUrl = cleaned[0].Url
	} else {
		item.LanUrl = ""
	}
	jb, err := json.Marshal(cleaned)
	if err != nil {
		return err
	}
	item.ExtraLinksJson = string(jb)
	return nil
}

func getToutiaoTitle(parsed *url.URL) string {
	host := strings.ToLower(parsed.Host)
	if !strings.Contains(host, "toutiao.com") {
		return ""
	}
	id := ""
	if m := reToutiaoArticle.FindStringSubmatch(parsed.Path); len(m) > 1 {
		id = m[1]
	} else if m := reToutiaoShortA.FindStringSubmatch(parsed.Path); len(m) > 1 {
		id = m[1]
	}
	if id == "" {
		return ""
	}
	apiURL := "https://m.toutiao.com/i" + id + "/info/"
	req, reqErr := http.NewRequest(http.MethodGet, apiURL, nil)
	if reqErr != nil {
		return ""
	}
	req.Header.Set("User-Agent", "Mozilla/5.0")
	resp, doErr := siteFavicon.SafeHTTPClient().Do(req)
	if doErr != nil {
		return ""
	}
	body, readErr := io.ReadAll(io.LimitReader(resp.Body, 512*1024))
	_ = resp.Body.Close()
	if readErr != nil {
		return ""
	}
	var obj map[string]any
	if json.Unmarshal(body, &obj) != nil {
		return ""
	}
	if data, ok := obj["data"].(map[string]any); ok {
		if t, ok := data["title"].(string); ok && strings.TrimSpace(t) != "" {
			return truncateRunes(strings.TrimSpace(t), 100)
		}
	}
	return ""
}

func (a *ItemIcon) Edit(c *gin.Context) {
	userInfo, _ := base.GetCurrentUserInfo(c)
	req := models.ItemIcon{}

	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}

	if req.ItemIconGroupId == 0 {
		apiReturn.ErrorParamFomat(c, "Group is mandatory")
		return
	}

	req.UserId = userInfo.ID
	req.Title = truncateRunes(strings.TrimSpace(req.Title), 200)
	req.Url = strings.TrimSpace(req.Url)
	req.LanUrl = strings.TrimSpace(req.LanUrl)
	req.Note = truncateRunes(req.Note, maxItemNoteRunes)
	req.Icon.NormalizeForSave()

	if !isSafeNavigationURL(req.Url) || !isSafeNavigationURL(req.LanUrl) {
		apiReturn.ErrorParamFomat(c, "URL scheme must be http or https")
		return
	}
	if err := normalizeAndSerializeExtraLinks(&req); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}

	// 校验目标分组归属当前用户，防跨用户挂载
	var groupCount int64
	if err := global.Db.Model(&models.ItemIconGroup{}).
		Where("id = ? AND user_id = ?", req.ItemIconGroupId, userInfo.ID).
		Count(&groupCount).Error; err != nil {
		apiReturn.ErrorDatabase(c, err.Error())
		return
	}
	if groupCount == 0 {
		apiReturn.ErrorNoAccess(c)
		return
	}

	// 增加重复性检查
	if req.Url != "" {
		var existItem models.ItemIcon
		checkDb := global.Db.Model(&models.ItemIcon{}).Where("url = ? AND user_id = ?", req.Url, req.UserId)
		if req.ID != 0 {
			checkDb = checkDb.Where("id != ?", req.ID)
		}
		if err := checkDb.First(&existItem).Error; err == nil {
			apiReturn.Error(c, "已有重复链接：["+existItem.Title+"]，请修改！")
			return
		}
	}

	if j, err := json.Marshal(req.Icon); err == nil {
		if len(j) > maxIconConfigJSONBytes {
			apiReturn.ErrorParamFomat(c, "Icon configuration is too large")
			return
		}
		req.IconJson = string(j)
	}

	if req.ID != 0 {
		// 先确认目标条目归属当前用户，避免 MySQL 未改动字段保存时 RowsAffected=0 误报 404
		var ownedCount int64
		if err := global.Db.Model(&models.ItemIcon{}).Where("id=? AND user_id=?", req.ID, userInfo.ID).Count(&ownedCount).Error; err != nil {
			apiReturn.ErrorDatabase(c, err.Error())
			return
		}
		if ownedCount == 0 {
			apiReturn.ErrorDataNotFound(c)
			return
		}

		updateField := []string{"IconJson", "Title", "Url", "LanUrl", "ExtraLinksJson", "Description", "Note", "OpenMethod", "ItemIconGroupId", "Pinned"}
		if req.Sort != 0 {
			updateField = append(updateField, "Sort")
		}
		if err := global.Db.Model(&models.ItemIcon{}).
			Select(updateField).
			Where("id=? AND user_id=?", req.ID, userInfo.ID).
			Updates(&req).Error; err != nil {
			apiReturn.ErrorDatabase(c, err.Error())
			return
		}
	} else {
		if req.Sort == 0 {
			req.Sort = 9999
		}
		if err := global.Db.Create(&req).Error; err != nil {
			apiReturn.ErrorDatabase(c, err.Error())
			return
		}
	}

	apiReturn.SuccessData(c, req)
}

// 添加多个图标
func (a *ItemIcon) AddMultiple(c *gin.Context) {
	userInfo, _ := base.GetCurrentUserInfo(c)
	req := []models.ItemIcon{}

	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}
	if len(req) == 0 {
		apiReturn.SuccessData(c, req)
		return
	}
	if len(req) > maxBatchAddIcons {
		apiReturn.ErrorParamFomat(c, fmt.Sprintf("Too many items in one batch (max %d)", maxBatchAddIcons))
		return
	}

	groupIDs := make([]int, 0, len(req))
	seenGroup := make(map[int]struct{})
	for i := range req {
		if req[i].ItemIconGroupId == 0 {
			apiReturn.ErrorParamFomat(c, "Group is mandatory")
			return
		}
		req[i].Url = strings.TrimSpace(req[i].Url)
		req[i].LanUrl = strings.TrimSpace(req[i].LanUrl)
		if !isSafeNavigationURL(req[i].Url) || !isSafeNavigationURL(req[i].LanUrl) {
			apiReturn.ErrorParamFomat(c, "URL scheme must be http or https")
			return
		}
		if err := normalizeAndSerializeExtraLinks(&req[i]); err != nil {
			apiReturn.ErrorParamFomat(c, err.Error())
			return
		}
		if _, ok := seenGroup[req[i].ItemIconGroupId]; !ok {
			seenGroup[req[i].ItemIconGroupId] = struct{}{}
			groupIDs = append(groupIDs, req[i].ItemIconGroupId)
		}
	}

	for i := 0; i < len(req); i++ {
		req[i].ID = 0
		req[i].UserId = userInfo.ID
		req[i].Title = truncateRunes(strings.TrimSpace(req[i].Title), 200)
		req[i].Note = truncateRunes(req[i].Note, maxItemNoteRunes)
		req[i].Icon.NormalizeForSave()
		if j, err := json.Marshal(req[i].Icon); err == nil {
			if len(j) > maxIconConfigJSONBytes {
				apiReturn.ErrorParamFomat(c, "Icon configuration is too large")
				return
			}
			req[i].IconJson = string(j)
		}
	}

	noAccess := false
	txErr := global.Db.Transaction(func(tx *gorm.DB) error {
		var ownedCount int64
		if err := tx.Model(&models.ItemIconGroup{}).
			Where("user_id = ? AND id IN ?", userInfo.ID, groupIDs).
			Count(&ownedCount).Error; err != nil {
			return err
		}
		if int(ownedCount) != len(groupIDs) {
			noAccess = true
			return gorm.ErrRecordNotFound
		}
		return tx.Create(&req).Error
	})
	if noAccess {
		apiReturn.ErrorNoAccess(c)
		return
	}
	if txErr != nil {
		apiReturn.ErrorDatabase(c, txErr.Error())
		return
	}

	apiReturn.SuccessData(c, req)
}

func decodeItemIcons(items []models.ItemIcon) {
	for k := range items {
		if items[k].IconJson != "" {
			_ = json.Unmarshal([]byte(items[k].IconJson), &items[k].Icon)
			items[k].Icon.Normalize()
		}
		if items[k].ExtraLinksJson != "" {
			var links []datatype.ItemExtraLink
			if err := json.Unmarshal([]byte(items[k].ExtraLinksJson), &links); err == nil && links != nil {
				items[k].ExtraLinks = links
			} else {
				items[k].ExtraLinks = []datatype.ItemExtraLink{}
			}
		} else if strings.TrimSpace(items[k].LanUrl) != "" {
			// 无损兼容历史内网地址记录
			items[k].ExtraLinks = []datatype.ItemExtraLink{
				{Title: "内网链接", Url: strings.TrimSpace(items[k].LanUrl)},
			}
		} else {
			items[k].ExtraLinks = []datatype.ItemExtraLink{}
		}
	}
}

func (a *ItemIcon) GetListByGroupId(c *gin.Context) {
	req := models.ItemIcon{}

	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}

	userInfo, _ := base.GetCurrentUserInfo(c)
	itemIcons := []models.ItemIcon{}

	if err := global.Db.Order("pinned DESC, sort ASC, created_at DESC").Find(&itemIcons, "item_icon_group_id = ? AND user_id=?", req.ItemIconGroupId, userInfo.ID).Error; err != nil {
		apiReturn.ErrorDatabase(c, err.Error())
		return
	}

	decodeItemIcons(itemIcons)
	apiReturn.SuccessListData(c, itemIcons, 0)
}

type itemGroupWithItems struct {
	models.ItemIconGroup
	Items []models.ItemIcon `json:"items"`
}

// GetListWithGroups 一次请求聚合返回某分类下所有分组及其已排序条目，彻底消除首页 N+1 瀑布请求
func (a *ItemIcon) GetListWithGroups(c *gin.Context) {
	userInfo, _ := base.GetCurrentUserInfo(c)
	readOnly := base.GetCurrentVisitMode(c) == base.VISIT_MODE_PUBLIC

	req := getListRequest{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil && err.Error() != "EOF" {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}

	groups, err := fetchOrInitUserGroups(global.Db, userInfo.ID, req.GroupType, readOnly)
	if err != nil {
		apiReturn.ErrorDatabase(c, err.Error())
		return
	}

	groupIDs := make([]uint, 0, len(groups))
	for _, g := range groups {
		groupIDs = append(groupIDs, g.ID)
	}

	itemsByGroup := make(map[int][]models.ItemIcon, len(groups))
	if len(groupIDs) > 0 {
		allItems := []models.ItemIcon{}
		if err := global.Db.
			Order("pinned DESC, sort ASC, created_at DESC").
			Where("user_id = ? AND item_icon_group_id IN ?", userInfo.ID, groupIDs).
			Find(&allItems).Error; err != nil {
			apiReturn.ErrorDatabase(c, err.Error())
			return
		}
		decodeItemIcons(allItems)
		for _, it := range allItems {
			itemsByGroup[it.ItemIconGroupId] = append(itemsByGroup[it.ItemIconGroupId], it)
		}
	}

	result := make([]itemGroupWithItems, 0, len(groups))
	for _, g := range groups {
		list := itemsByGroup[int(g.ID)]
		if list == nil {
			list = []models.ItemIcon{}
		}
		result = append(result, itemGroupWithItems{
			ItemIconGroup: g,
			Items:         list,
		})
	}

	apiReturn.SuccessListData(c, result, int64(len(result)))
}

func (a *ItemIcon) Deletes(c *gin.Context) {
	req := commonApiStructs.RequestDeleteIds[uint]{}

	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}
	if len(req.Ids) == 0 {
		apiReturn.Success(c)
		return
	}

	userInfo, _ := base.GetCurrentUserInfo(c)
	if err := global.Db.Delete(&models.ItemIcon{}, "id in ? AND user_id=?", req.Ids, userInfo.ID).Error; err != nil {
		apiReturn.ErrorDatabase(c, err.Error())
		return
	}

	apiReturn.Success(c)
}

// 保存排序（同时支持同分类跨组拖拽排序，校验目标分组归属当前用户）
func (a *ItemIcon) SaveSort(c *gin.Context) {
	req := panelApiStructs.ItemIconSaveSortRequest{}

	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}
	if req.ItemIconGroupId == 0 {
		apiReturn.ErrorParamFomat(c, "Group is mandatory")
		return
	}

	userInfo, _ := base.GetCurrentUserInfo(c)

	// 校验目标分组归属当前用户，防跨用户挂载
	var groupCount int64
	if err := global.Db.Model(&models.ItemIconGroup{}).
		Where("id = ? AND user_id = ?", req.ItemIconGroupId, userInfo.ID).
		Count(&groupCount).Error; err != nil {
		apiReturn.ErrorDatabase(c, err.Error())
		return
	}
	if groupCount == 0 {
		apiReturn.ErrorNoAccess(c)
		return
	}

	transactionErr := global.Db.Transaction(func(tx *gorm.DB) error {
		for _, v := range req.SortItems {
			if err := tx.Model(&models.ItemIcon{}).
				Where("user_id=? AND id=?", userInfo.ID, v.Id).
				Updates(map[string]any{
					"item_icon_group_id": req.ItemIconGroupId,
					"sort":               v.Sort,
				}).Error; err != nil {
				return err
			}
		}
		return nil
	})

	if transactionErr != nil {
		apiReturn.ErrorDatabase(c, transactionErr.Error())
		return
	}

	apiReturn.Success(c)
}

// 支持获取并直接下载对方网站图标到服务器（单次拉取 HTML 同步解析标题与图标）
func (a *ItemIcon) GetSiteFavicon(c *gin.Context) {
	userInfo, _ := base.GetCurrentUserInfo(c)
	req := panelApiStructs.ItemIconGetSiteFaviconReq{}

	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}

	targetURL := strings.TrimSpace(req.Url)
	parsedURL, err := siteFavicon.ValidateTargetURL(targetURL)
	if err != nil {
		apiReturn.Error(c, "acquisition failed: invalid url")
		return
	}

	resp := panelApiStructs.ItemIconGetSiteFaviconResp{}
	rawTitle, fullUrl := siteFavicon.FetchPageMeta(targetURL)
	if tt := getToutiaoTitle(parsedURL); tt != "" {
		rawTitle = tt
	}
	if rawTitle != "" {
		cleaned := reWhitespace.ReplaceAllString(html.UnescapeString(strings.TrimSpace(rawTitle)), " ")
		resp.PageTitle = truncateRunes(cleaned, 100)
	}

	if fullUrl != "" {
		configUpload := strings.TrimRight(strings.TrimSpace(global.Config.GetValueString("base", "source_path")), "/")
		if configUpload == "" {
			configUpload = "./uploads"
		}
		savePath := fmt.Sprintf("%s/%d/%d/%d/", configUpload, time.Now().Year(), time.Now().Month(), time.Now().Day())
		_ = os.MkdirAll(savePath, 0755)

		if savedPath, dlErr := siteFavicon.DownloadImage(fullUrl, savePath, 1024*1024); dlErr == nil && savedPath != "" {
			ext := strings.ToLower(path.Ext(savedPath))
			mFile := models.File{}
			if _, addErr := mFile.AddFile(userInfo.ID, parsedURL.Host, ext, savedPath, "icon"); addErr == nil {
				resp.IconUrl = igoutuPublicURL(savedPath)
			} else {
				_ = os.Remove(savedPath)
			}
		}
	}

	if resp.IconUrl == "" && strings.TrimSpace(resp.PageTitle) == "" {
		apiReturn.Error(c, "acquisition failed")
		return
	}

	apiReturn.SuccessData(c, resp)
}
