package panel

import (
	"encoding/base64"
	"encoding/json"
	"errors"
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
	maxSortItemsPerRequest = 500
	maxOverwriteGroups     = 200
	maxOverwriteTotalItems = 5000
	maxIconConfigJSONBytes = 64*1024 - 1
	maxItemNoteRunes       = 4000
	maxUrlTitleRunes       = 30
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

// sanitizeNavigationURL 剔除控制字符并校验仅允许空值、http://、https:// 或站内单斜杠 / 路径，拒绝 //、/\ 与 javascript:/data:/vbscript:
func sanitizeNavigationURL(raw string) (string, bool) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", true
	}
	cleaned := strings.Map(func(r rune) rune {
		if r <= 0x20 || r == 0x7f {
			return -1
		}
		return r
	}, s)
	if cleaned == "" {
		return "", true
	}
	if strings.HasPrefix(cleaned, "/") {
		if strings.HasPrefix(cleaned, "//") || strings.HasPrefix(cleaned, "/\\") {
			return "", false
		}
		return truncateRunes(cleaned, 1000), true
	}
	u, err := url.Parse(cleaned)
	if err != nil {
		return "", false
	}
	scheme := strings.ToLower(u.Scheme)
	if (scheme == "http" || scheme == "https") && u.Host != "" {
		return truncateRunes(cleaned, 1000), true
	}
	return "", false
}

// isSafeNavigationURL 保持兼容包装
func isSafeNavigationURL(raw string) bool {
	_, ok := sanitizeNavigationURL(raw)
	return ok
}

// isSafeIconSrc 校验图标图片路径：仅允许空值、站内 / 路径、http(s)://、常见位图 base64 data URI 或经安全清洗校验的 SVG base64 data URI
func isSafeIconSrc(raw string) bool {
	s := strings.TrimSpace(raw)
	if s == "" {
		return true
	}
	for i := 0; i < len(s); i++ {
		if s[i] <= 0x20 || s[i] == 0x7f {
			return false
		}
	}
	lower := strings.ToLower(s)
	if strings.HasPrefix(lower, "data:image/png;base64,") ||
		strings.HasPrefix(lower, "data:image/jpeg;base64,") ||
		strings.HasPrefix(lower, "data:image/jpg;base64,") ||
		strings.HasPrefix(lower, "data:image/gif;base64,") ||
		strings.HasPrefix(lower, "data:image/webp;base64,") ||
		strings.HasPrefix(lower, "data:image/x-icon;base64,") ||
		strings.HasPrefix(lower, "data:image/vnd.microsoft.icon;base64,") ||
		strings.HasPrefix(lower, "data:image/avif;base64,") {
		return len(s) <= maxIconConfigJSONBytes
	}
	const svgBase64Prefix = "data:image/svg+xml;base64,"
	if strings.HasPrefix(lower, svgBase64Prefix) {
		if len(s) > maxIconConfigJSONBytes {
			return false
		}
		payload := s[len(svgBase64Prefix):]
		decoded, err := base64.StdEncoding.DecodeString(payload)
		if err != nil {
			decoded, err = base64.RawStdEncoding.DecodeString(payload)
			if err != nil {
				return false
			}
		}
		return siteFavicon.IsSafeSVGContent(decoded)
	}
	if len(s) > 2048 {
		return false
	}
	if strings.HasPrefix(s, "/") && !strings.HasPrefix(s, "//") && !strings.HasPrefix(s, "/\\") {
		return true
	}
	u, err := url.Parse(s)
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
		cleanURL, ok := sanitizeNavigationURL(u)
		if !ok {
			return fmt.Errorf("URL scheme must be http or https")
		}
		if len(cleaned) >= datatype.MaxItemExtraLink {
			return fmt.Errorf("Too many extra links (max %d)", datatype.MaxItemExtraLink)
		}
		cleaned = append(cleaned, datatype.ItemExtraLink{
			Title: truncateRunes(strings.TrimSpace(lk.Title), 30),
			Url:   cleanURL,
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
	req.UrlTitle = truncateRunes(strings.TrimSpace(req.UrlTitle), maxUrlTitleRunes)
	req.Description = truncateRunes(strings.TrimSpace(req.Description), 1000)
	req.Note = truncateRunes(req.Note, maxItemNoteRunes)
	req.Icon.NormalizeForSave()

	cleanURL, okURL := sanitizeNavigationURL(req.Url)
	cleanLanURL, okLan := sanitizeNavigationURL(req.LanUrl)
	if !okURL || !okLan {
		apiReturn.ErrorParamFomat(c, "URL scheme must be http or https")
		return
	}
	req.Url = cleanURL
	req.LanUrl = cleanLanURL

	if err := normalizeAndSerializeExtraLinks(&req); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}

	iconBytes, marshalErr := json.Marshal(req.Icon)
	if marshalErr != nil {
		apiReturn.ErrorParamFomat(c, "Invalid icon configuration")
		return
	}
	if len(iconBytes) > maxIconConfigJSONBytes {
		apiReturn.ErrorParamFomat(c, "Icon configuration is too large")
		return
	}
	if !isSafeIconSrc(req.Icon.Src) {
		apiReturn.ErrorParamFomat(c, "Invalid icon src URL")
		return
	}
	req.IconJson = string(iconBytes)

	var (
		errNoGroup    = errors.New("group no access")
		errNotOwned   = errors.New("item not owned")
		duplicateHint string
	)

	txErr := global.Db.Transaction(func(tx *gorm.DB) error {
		// 事务内校验目标分组归属当前用户，防止并发删组写入悬空记录
		var groupCount int64
		if err := tx.Model(&models.ItemIconGroup{}).
			Where("id = ? AND user_id = ?", req.ItemIconGroupId, userInfo.ID).
			Count(&groupCount).Error; err != nil {
			return err
		}
		if groupCount == 0 {
			return errNoGroup
		}

		// 重复链接检查（区分真实 DB 错误与 ErrRecordNotFound）
		if req.Url != "" {
			var existItem models.ItemIcon
			checkDb := tx.Model(&models.ItemIcon{}).Where("url = ? AND user_id = ?", req.Url, req.UserId)
			if req.ID != 0 {
				checkDb = checkDb.Where("id != ?", req.ID)
			}
			findErr := checkDb.First(&existItem).Error
			if findErr == nil {
				duplicateHint = existItem.Title
				return errors.New("duplicate url")
			}
			if !errors.Is(findErr, gorm.ErrRecordNotFound) {
				return findErr
			}
		}

		if req.ID != 0 {
			var ownedCount int64
			if err := tx.Model(&models.ItemIcon{}).Where("id=? AND user_id=?", req.ID, userInfo.ID).Count(&ownedCount).Error; err != nil {
				return err
			}
			if ownedCount == 0 {
				return errNotOwned
			}

			updateField := []string{"IconJson", "Title", "Url", "UrlTitle", "LanUrl", "ExtraLinksJson", "Description", "Note", "OpenMethod", "ItemIconGroupId", "Pinned"}
			if req.Sort != 0 {
				updateField = append(updateField, "Sort")
			}
			return tx.Model(&models.ItemIcon{}).
				Select(updateField).
				Where("id=? AND user_id=?", req.ID, userInfo.ID).
				Updates(&req).Error
		}

		if req.Sort == 0 {
			req.Sort = 9999
		}
		return tx.Create(&req).Error
	})

	if txErr != nil {
		if errors.Is(txErr, errNoGroup) {
			apiReturn.ErrorNoAccess(c)
			return
		}
		if errors.Is(txErr, errNotOwned) {
			apiReturn.ErrorDataNotFound(c)
			return
		}
		if duplicateHint != "" {
			apiReturn.Error(c, "已有重复链接：["+duplicateHint+"]，请修改！")
			return
		}
		apiReturn.ErrorDatabase(c, txErr.Error())
		return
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
			apiReturn.ErrorParamFomat(c, fmt.Sprintf("Item #%d: group is mandatory", i+1))
			return
		}
		cleanURL, okURL := sanitizeNavigationURL(req[i].Url)
		cleanLanURL, okLan := sanitizeNavigationURL(req[i].LanUrl)
		if !okURL || !okLan {
			apiReturn.ErrorParamFomat(c, fmt.Sprintf("Item #%d: URL scheme must be http or https", i+1))
			return
		}
		req[i].Url = cleanURL
		req[i].LanUrl = cleanLanURL
		if err := normalizeAndSerializeExtraLinks(&req[i]); err != nil {
			apiReturn.ErrorParamFomat(c, fmt.Sprintf("Item #%d: %v", i+1, err))
			return
		}
		req[i].ID = 0
		req[i].UserId = userInfo.ID
		req[i].Title = truncateRunes(strings.TrimSpace(req[i].Title), 200)
		req[i].UrlTitle = truncateRunes(strings.TrimSpace(req[i].UrlTitle), maxUrlTitleRunes)
		req[i].Description = truncateRunes(strings.TrimSpace(req[i].Description), 1000)
		req[i].Note = truncateRunes(req[i].Note, maxItemNoteRunes)
		if req[i].OpenMethod == 0 {
			req[i].OpenMethod = 2
		}
		if req[i].Sort == 0 {
			req[i].Sort = i + 1
		}
		// 先清理切换图标类型残留的无效字段，再检查配置体积与 src 协议安全
		req[i].Icon.NormalizeForSave()
		j, err := json.Marshal(req[i].Icon)
		if err != nil {
			apiReturn.ErrorParamFomat(c, fmt.Sprintf("Item #%d: invalid icon configuration", i+1))
			return
		}
		if len(j) > maxIconConfigJSONBytes {
			apiReturn.ErrorParamFomat(c, fmt.Sprintf("Item #%d: icon configuration is too large", i+1))
			return
		}
		if !isSafeIconSrc(req[i].Icon.Src) {
			apiReturn.ErrorParamFomat(c, fmt.Sprintf("Item #%d: invalid icon src URL", i+1))
			return
		}
		req[i].IconJson = string(j)
		if _, ok := seenGroup[req[i].ItemIconGroupId]; !ok {
			seenGroup[req[i].ItemIconGroupId] = struct{}{}
			groupIDs = append(groupIDs, req[i].ItemIconGroupId)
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
			if err := json.Unmarshal([]byte(items[k].IconJson), &items[k].Icon); err != nil && global.Logger != nil {
				global.Logger.Warnf("decodeItemIcons invalid icon_json on item %d: %v", items[k].ID, err)
			}
			items[k].Icon.Normalize()
		}
		extraDecoded := false
		if items[k].ExtraLinksJson != "" {
			var links []datatype.ItemExtraLink
			if err := json.Unmarshal([]byte(items[k].ExtraLinksJson), &links); err == nil && links != nil {
				items[k].ExtraLinks = links
				extraDecoded = true
			} else if err != nil && global.Logger != nil {
				global.Logger.Warnf("decodeItemIcons invalid extra_links_json on item %d: %v", items[k].ID, err)
			}
		}
		if !extraDecoded {
			if strings.TrimSpace(items[k].LanUrl) != "" {
				// 无损兼容历史内网地址记录（含 ExtraLinksJson 损坏时的安全兜底）
				items[k].ExtraLinks = []datatype.ItemExtraLink{
					{Title: "内网链接", Url: strings.TrimSpace(items[k].LanUrl)},
				}
			} else {
				items[k].ExtraLinks = []datatype.ItemExtraLink{}
			}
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

	if base.GetCurrentVisitMode(c) == base.VISIT_MODE_PUBLIC {
		var publicGroupCount int64
		if err := global.Db.Model(&models.ItemIconGroup{}).
			Where("id = ? AND user_id = ? AND (is_private = ? OR is_private IS NULL)", req.ItemIconGroupId, userInfo.ID, false).
			Count(&publicGroupCount).Error; err != nil {
			apiReturn.ErrorDatabase(c, err.Error())
			return
		}
		if publicGroupCount == 0 {
			apiReturn.SuccessListData(c, itemIcons, 0)
			return
		}
	}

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
	if len(req.SortItems) > maxSortItemsPerRequest {
		apiReturn.ErrorParamFomat(c, fmt.Sprintf("Too many sort items (max %d)", maxSortItemsPerRequest))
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

type saveSortBatchReq struct {
	Groups []panelApiStructs.ItemIconSaveSortRequest `json:"groups"`
}

// SaveSortBatch 在单一数据库事务内原子保存多个分组的排序与归属变更，杜绝跨组拖拽或右键移组时的半提交数据撕裂
func (a *ItemIcon) SaveSortBatch(c *gin.Context) {
	req := saveSortBatchReq{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}
	if len(req.Groups) == 0 {
		apiReturn.Success(c)
		return
	}
	if len(req.Groups) > 20 {
		apiReturn.ErrorParamFomat(c, "Too many groups in one batch")
		return
	}

	totalItems := 0
	groupIDs := make([]uint, 0, len(req.Groups))
	seenGroup := make(map[uint]struct{}, len(req.Groups))
	for _, g := range req.Groups {
		if g.ItemIconGroupId == 0 {
			apiReturn.ErrorParamFomat(c, "Group is mandatory")
			return
		}
		totalItems += len(g.SortItems)
		if totalItems > maxSortItemsPerRequest {
			apiReturn.ErrorParamFomat(c, fmt.Sprintf("Too many sort items (max %d)", maxSortItemsPerRequest))
			return
		}
		if _, ok := seenGroup[g.ItemIconGroupId]; !ok {
			seenGroup[g.ItemIconGroupId] = struct{}{}
			groupIDs = append(groupIDs, g.ItemIconGroupId)
		}
	}

	userInfo, _ := base.GetCurrentUserInfo(c)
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
		for _, g := range req.Groups {
			for _, v := range g.SortItems {
				if err := tx.Model(&models.ItemIcon{}).
					Where("user_id=? AND id=?", userInfo.ID, v.Id).
					Updates(map[string]any{
						"item_icon_group_id": g.ItemIconGroupId,
						"sort":               v.Sort,
					}).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
	if noAccess {
		apiReturn.ErrorNoAccess(c)
		return
	}
	if txErr != nil {
		apiReturn.ErrorDatabase(c, txErr.Error())
		return
	}
	apiReturn.Success(c)
}

type importOverwriteGroup struct {
	Title       string            `json:"title"`
	Icon        string            `json:"icon"`
	Description string            `json:"description"`
	Sort        int               `json:"sort"`
	GroupType   string            `json:"groupType"`
	IsPrivate   bool              `json:"isPrivate"`
	Items       []models.ItemIcon `json:"items"`
	Children    []models.ItemIcon `json:"children"`
}

type importOverwriteReq struct {
	Groups []importOverwriteGroup `json:"groups"`
}

// ImportOverwrite 在单一事务内原子执行覆盖导入：先全量校验所有分组与条目合法性，校验全通过后再清空旧数据并写入新数据，任意失败整批回滚。
func (a *ItemIcon) ImportOverwrite(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 10*1024*1024)
	userInfo, _ := base.GetCurrentUserInfo(c)
	req := importOverwriteReq{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}
	if len(req.Groups) == 0 {
		apiReturn.ErrorParamFomat(c, "Import groups cannot be empty")
		return
	}
	if len(req.Groups) > maxOverwriteGroups {
		apiReturn.ErrorParamFomat(c, fmt.Sprintf("Too many groups (max %d)", maxOverwriteGroups))
		return
	}

	type preparedGroup struct {
		group models.ItemIconGroup
		items []models.ItemIcon
	}

	prepared := make([]preparedGroup, 0, len(req.Groups))
	totalItems := 0
	for gi, g := range req.Groups {
		title := truncateRunes(strings.TrimSpace(g.Title), 200)
		if title == "" {
			apiReturn.ErrorParamFomat(c, fmt.Sprintf("Group #%d title is empty", gi+1))
			return
		}
		sortVal := g.Sort
		if sortVal == 0 {
			sortVal = gi + 1
		}
		grp := models.ItemIconGroup{
			Title:       title,
			Icon:        truncateRunes(strings.TrimSpace(g.Icon), 200),
			Description: truncateRunes(strings.TrimSpace(g.Description), 500),
			Sort:        sortVal,
			GroupType:   normalizeGroupType(g.GroupType),
			IsPrivate:   g.IsPrivate,
			UserId:      userInfo.ID,
		}
		if grp.Icon == "" {
			grp.Icon = "lucide:folder"
		}

		rawChildren := g.Items
		if len(rawChildren) == 0 {
			rawChildren = g.Children
		}
		items := make([]models.ItemIcon, 0, len(rawChildren))
		for ii, child := range rawChildren {
			totalItems++
			if totalItems > maxOverwriteTotalItems {
				apiReturn.ErrorParamFomat(c, fmt.Sprintf("Too many total items (max %d)", maxOverwriteTotalItems))
				return
			}
			cleanURL, okURL := sanitizeNavigationURL(child.Url)
			cleanLanURL, okLan := sanitizeNavigationURL(child.LanUrl)
			if !okURL || !okLan {
				apiReturn.ErrorParamFomat(c, fmt.Sprintf("Group %q item #%d has invalid URL scheme", title, ii+1))
				return
			}
			child.Icon.NormalizeForSave()
			item := models.ItemIcon{
				Title:       truncateRunes(strings.TrimSpace(child.Title), 200),
				Url:         cleanURL,
				UrlTitle:    truncateRunes(strings.TrimSpace(child.UrlTitle), maxUrlTitleRunes),
				LanUrl:      cleanLanURL,
				ExtraLinks:  child.ExtraLinks,
				Description: truncateRunes(strings.TrimSpace(child.Description), 1000),
				Note:        truncateRunes(child.Note, maxItemNoteRunes),
				OpenMethod:  child.OpenMethod,
				Sort:        child.Sort,
				Pinned:      child.Pinned,
				Icon:        child.Icon,
				UserId:      userInfo.ID,
			}
			if item.OpenMethod == 0 {
				item.OpenMethod = 2
			}
			if item.Sort == 0 {
				item.Sort = ii + 1
			}
			if err := normalizeAndSerializeExtraLinks(&item); err != nil {
				apiReturn.ErrorParamFomat(c, fmt.Sprintf("Group %q item #%d: %v", title, ii+1, err))
				return
			}
			iconBytes, err := json.Marshal(item.Icon)
			if err != nil || len(iconBytes) > maxIconConfigJSONBytes {
				apiReturn.ErrorParamFomat(c, fmt.Sprintf("Group %q item #%d has invalid icon config", title, ii+1))
				return
			}
			if !isSafeIconSrc(item.Icon.Src) {
				apiReturn.ErrorParamFomat(c, fmt.Sprintf("Group %q item #%d has invalid icon src", title, ii+1))
				return
			}
			item.IconJson = string(iconBytes)
			items = append(items, item)
		}
		prepared = append(prepared, preparedGroup{group: grp, items: items})
	}

	unlock := lockGroupInit(userInfo.ID)
	defer unlock()

	txErr := global.Db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Delete(&models.ItemIcon{}, "user_id = ?", userInfo.ID).Error; err != nil {
			return err
		}
		if err := tx.Delete(&models.ItemIconGroup{}, "user_id = ?", userInfo.ID).Error; err != nil {
			return err
		}
		for i := range prepared {
			if err := tx.Create(&prepared[i].group).Error; err != nil {
				return err
			}
			if len(prepared[i].items) == 0 {
				continue
			}
			gid := int(prepared[i].group.ID)
			for j := range prepared[i].items {
				prepared[i].items[j].ItemIconGroupId = gid
			}
			if err := tx.CreateInBatches(&prepared[i].items, 100).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if txErr != nil {
		apiReturn.ErrorDatabase(c, txErr.Error())
		return
	}
	apiReturn.SuccessData(c, gin.H{
		"groups": len(prepared),
		"items":  totalItems,
	})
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
		if mkErr := os.MkdirAll(savePath, 0755); mkErr != nil {
			if global.Logger != nil {
				global.Logger.Warnf("GetSiteFavicon mkdir %s failed: %v", savePath, mkErr)
			}
		} else if savedPath, dlErr := siteFavicon.DownloadImage(fullUrl, savePath, 1024*1024); dlErr == nil && savedPath != "" {
			ext := strings.ToLower(path.Ext(savedPath))
			mFile := models.File{}
			hostName := truncateRunes(strings.TrimSpace(parsedURL.Host), 255)
			if _, addErr := mFile.AddFile(userInfo.ID, hostName, ext, savedPath, "icon"); addErr == nil {
				resp.IconUrl = igoutuPublicURL(savedPath)
			} else {
				if global.Logger != nil {
					global.Logger.Warnf("GetSiteFavicon AddFile failed: %v", addErr)
				}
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
