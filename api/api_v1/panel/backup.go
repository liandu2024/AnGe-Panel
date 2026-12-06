package panel

import (
	"archive/zip"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	neturl "net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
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

const (
	backupFormatTag                    = "ange-panel-backup"
	backupManifestVersion              = 2
	maxBackupZipUploadBytes            = 256 * 1024 * 1024 // 最大 256MB 压缩包上传
	maxBackupZipTotalUncompressedBytes = 384 * 1024 * 1024 // 最大 384MB 解压总大小
	maxBackupAssetFileBytes            = 20 * 1024 * 1024  // 单张图片最大 20MB
	maxBackupSVGFileBytes              = 1 * 1024 * 1024   // 单个 SVG 最大 1MB
	maxBackupConfigJSONBytes           = 10 * 1024 * 1024  // 配置文件 JSON 最大 10MB
	maxBackupUserConfigJSONBytes       = 1 * 1024 * 1024   // 面板样式配置最大 1MB
	maxBackupZipEntries                = 2000              // 压缩包最大条目数
)

var (
	backupAllowedImageExtSet = map[string]struct{}{
		".png":  {},
		".jpg":  {},
		".jpeg": {},
		".gif":  {},
		".webp": {},
		".svg":  {},
		".ico":  {},
	}
	backupSafeBasenameRe = regexp.MustCompile(`[^a-zA-Z0-9._-]+`)
)

type preparedImportGroup struct {
	group models.ItemIconGroup
	items []models.ItemIcon
}

type backupUserConfig struct {
	Panel        map[string]interface{} `json:"panel,omitempty"`
	SearchEngine map[string]interface{} `json:"searchEngine,omitempty"`
}

type backupFileMeta struct {
	ZipPath   string `json:"zipPath"`
	PublicUrl string `json:"publicUrl"`
	FileName  string `json:"fileName"`
	Ext       string `json:"ext"`
	FileType  string `json:"fileType"`
}

type backupExportItem struct {
	Icon        datatype.ItemIconIconInfo `json:"icon"`
	Sort        int                       `json:"sort"`
	Title       string                    `json:"title"`
	Url         string                    `json:"url"`
	UrlTitle    string                    `json:"urlTitle"`
	LanUrl      string                    `json:"lanUrl"`
	ExtraLinks  []datatype.ItemExtraLink  `json:"extraLinks"`
	Description string                    `json:"description"`
	Note        string                    `json:"note"`
	OpenMethod  int                       `json:"openMethod"`
	Pinned      bool                      `json:"pinned"`
}

type backupExportGroup struct {
	Title       string             `json:"title"`
	Icon        string             `json:"icon"`
	Description string             `json:"description"`
	Sort        int                `json:"sort"`
	GroupType   string             `json:"groupType"`
	IsPrivate   bool               `json:"isPrivate"`
	Children    []backupExportItem `json:"children"`
}

type backupManifest struct {
	Version    int                 `json:"version"`
	Format     string              `json:"format"`
	AppName    string              `json:"appName"`
	ExportTime string              `json:"exportTime"`
	AppVersion string              `json:"appVersion"`
	Icons      []backupExportGroup `json:"icons"`
	UserConfig *backupUserConfig   `json:"userConfig,omitempty"`
	Files      []backupFileMeta    `json:"files,omitempty"`
	MD5        string              `json:"md5"`
}

type backupImportManifest struct {
	Version    any                    `json:"version"`
	Format     string                 `json:"format"`
	AppName    string                 `json:"appName"`
	ExportTime string                 `json:"exportTime"`
	AppVersion string                 `json:"appVersion"`
	Icons      []importOverwriteGroup `json:"icons"`
	UserConfig *backupUserConfig      `json:"userConfig"`
	Files      []backupFileMeta       `json:"files"`
	MD5        string                 `json:"md5"`
}

func backupUploadBaseDir() string {
	dir := ""
	if global.Config != nil {
		dir = strings.TrimRight(strings.TrimSpace(global.Config.GetValueString("base", "source_path")), "/")
	}
	if dir == "" {
		return "./uploads"
	}
	return dir
}

func backupUploadMountPrefix(baseDir string) string {
	cleaned := filepath.ToSlash(filepath.Clean(strings.TrimSpace(baseDir)))
	cleaned = strings.TrimPrefix(cleaned, "./")
	for strings.HasPrefix(cleaned, "../") {
		cleaned = strings.TrimPrefix(cleaned, "../")
	}
	cleaned = strings.TrimLeft(cleaned, "/")
	if cleaned == "" || cleaned == "." {
		cleaned = "uploads"
	}
	return "/" + strings.TrimRight(cleaned, "/") + "/"
}

func backupResolvePathWithAncestors(absPath string) string {
	cur := absPath
	var suffix []string
	for {
		if resolved, err := filepath.EvalSymlinks(cur); err == nil {
			for i := len(suffix) - 1; i >= 0; i-- {
				resolved = filepath.Join(resolved, suffix[i])
			}
			return resolved
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return absPath
		}
		suffix = append(suffix, filepath.Base(cur))
		cur = parent
	}
}

func backupIsPathWithinBaseDir(baseDir, target string) bool {
	if strings.TrimSpace(baseDir) == "" || strings.TrimSpace(target) == "" {
		return false
	}
	absBase, err1 := filepath.Abs(baseDir)
	absTarget, err2 := filepath.Abs(target)
	if err1 != nil || err2 != nil {
		return false
	}
	absBase = backupResolvePathWithAncestors(absBase)
	absTarget = backupResolvePathWithAncestors(absTarget)

	rel, err := filepath.Rel(absBase, absTarget)
	if err != nil {
		return false
	}
	return rel != "." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && rel != ".."
}

func backupNormalizeLocalKey(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	lower := strings.ToLower(s)
	if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") || strings.HasPrefix(lower, "data:") {
		return ""
	}
	if idx := strings.IndexAny(s, "?#"); idx >= 0 {
		s = s[:idx]
	}
	s = strings.ReplaceAll(s, "\\", "/")
	if strings.HasPrefix(s, "./") {
		s = s[1:]
	} else if !strings.HasPrefix(s, "/") {
		s = "/" + s
	}
	s = path.Clean(s)
	if s == "/" || s == "." || strings.HasPrefix(s, "/assets/") || strings.HasPrefix(s, "/..") {
		return ""
	}
	return s
}

// resolveLocalUploadFile 将数据库路径或公开 URL 严格解析到 uploadBaseDir 下的真实文件路径与相对路径（POSIX）
func resolveLocalUploadFile(baseDir, raw string) (diskPath, relPosix, publicURL string, ok bool) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", "", "", false
	}
	lower := strings.ToLower(trimmed)
	if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") || strings.HasPrefix(lower, "data:") {
		return "", "", "", false
	}
	if idx := strings.IndexAny(trimmed, "?#"); idx >= 0 {
		trimmed = trimmed[:idx]
	}
	if strings.HasPrefix(trimmed, "/assets/") || strings.HasPrefix(trimmed, "assets/") {
		return "", "", "", false
	}

	mountPrefix := backupUploadMountPrefix(baseDir)
	candidates := make([]string, 0, 4)

	// 1. 直接就是 baseDir 下的路径（例如 ./uploads/2026/... 或测试时的 /tmp/.../uploads/...）
	if backupIsPathWithinBaseDir(baseDir, trimmed) {
		candidates = append(candidates, trimmed)
	}
	// 2. 去掉当前挂载前缀（例如 /uploads/... 或自定义 mountPrefix）
	normSlash := strings.ReplaceAll(trimmed, "\\", "/")
	if strings.HasPrefix(normSlash, mountPrefix) {
		rel := strings.TrimPrefix(normSlash, mountPrefix)
		candidates = append(candidates, filepath.Join(baseDir, filepath.FromSlash(rel)))
	}
	if strings.HasPrefix(normSlash, "/uploads/") {
		rel := strings.TrimPrefix(normSlash, "/uploads/")
		candidates = append(candidates, filepath.Join(baseDir, filepath.FromSlash(rel)))
	} else if strings.HasPrefix(normSlash, "./uploads/") {
		rel := strings.TrimPrefix(normSlash, "./uploads/")
		candidates = append(candidates, filepath.Join(baseDir, filepath.FromSlash(rel)))
	} else if strings.HasPrefix(normSlash, "uploads/") {
		rel := strings.TrimPrefix(normSlash, "uploads/")
		candidates = append(candidates, filepath.Join(baseDir, filepath.FromSlash(rel)))
	}

	absBase, err := filepath.Abs(baseDir)
	if err != nil {
		return "", "", "", false
	}
	absBase = backupResolvePathWithAncestors(absBase)

	for _, cand := range candidates {
		if !backupIsPathWithinBaseDir(baseDir, cand) {
			continue
		}
		info, statErr := os.Stat(cand)
		if statErr != nil || info.IsDir() {
			continue
		}
		absCand, err := filepath.Abs(cand)
		if err != nil {
			continue
		}
		absCand = backupResolvePathWithAncestors(absCand)
		rel, err := filepath.Rel(absBase, absCand)
		if err != nil || rel == "." || strings.HasPrefix(rel, "..") {
			continue
		}
		relSlash := filepath.ToSlash(rel)
		pub := strings.TrimRight(mountPrefix, "/") + "/" + relSlash
		return cand, relSlash, pub, true
	}
	return "", "", "", false
}

func validateBackupImageBytes(ext string, data []byte) error {
	ext = strings.ToLower(strings.TrimSpace(ext))
	if _, ok := backupAllowedImageExtSet[ext]; !ok {
		return fmt.Errorf("unsupported image extension %q", ext)
	}
	if len(data) == 0 {
		return errors.New("empty image file")
	}
	if ext == ".svg" {
		if len(data) > maxBackupSVGFileBytes {
			return errors.New("SVG file too large")
		}
		if !siteFavicon.IsSafeSVGContent(data) {
			return errors.New("unsafe SVG content")
		}
		return nil
	}
	if len(data) > maxBackupAssetFileBytes {
		return errors.New("image file too large")
	}
	sample := data
	if len(sample) > 512 {
		sample = sample[:512]
	}
	sniff := strings.ToLower(http.DetectContentType(sample))
	switch ext {
	case ".png":
		if sniff != "image/png" {
			return errors.New("invalid png content")
		}
	case ".jpg", ".jpeg":
		if sniff != "image/jpeg" {
			return errors.New("invalid jpeg content")
		}
	case ".gif":
		if sniff != "image/gif" {
			return errors.New("invalid gif content")
		}
	case ".webp":
		if sniff != "image/webp" {
			return errors.New("invalid webp content")
		}
	case ".ico":
		isICO := len(sample) >= 4 && sample[0] == 0x00 && sample[1] == 0x00 && sample[2] == 0x01 && sample[3] == 0x00
		if !isICO && sniff != "image/png" && sniff != "image/x-icon" && sniff != "image/vnd.microsoft.icon" {
			return errors.New("invalid ico content")
		}
	default:
		return errors.New("unsupported image extension")
	}
	return nil
}

func sanitizeBackupBasename(raw string, ext string) string {
	baseName := strings.TrimSpace(path.Base(strings.ReplaceAll(raw, "\\", "/")))
	baseName = backupSafeBasenameRe.ReplaceAllString(baseName, "_")
	baseName = strings.Trim(baseName, "._-")
	if baseName == "" {
		return "asset" + ext
	}
	if !strings.EqualFold(path.Ext(baseName), ext) {
		baseName += ext
	}
	if len(baseName) > 120 {
		stem := strings.TrimSuffix(baseName, path.Ext(baseName))
		if len(stem) > 100 {
			stem = stem[:100]
		}
		baseName = stem + ext
	}
	return baseName
}

func rewriteLocalAssetURL(raw string, rewriteMap map[string]string) string {
	if len(rewriteMap) == 0 {
		return raw
	}
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return raw
	}
	if mapped, ok := rewriteMap[trimmed]; ok {
		return mapped
	}
	if key := backupNormalizeLocalKey(trimmed); key != "" {
		if mapped, ok := rewriteMap[key]; ok {
			return mapped
		}
		// 兼容自定义 source_path 导出后迁移到默认 /uploads 或反向迁移时的路径后缀匹配
		if idx := strings.Index(key, "/uploads/"); idx >= 0 {
			sub := key[idx:]
			if mapped, ok := rewriteMap[sub]; ok {
				return mapped
			}
		}
	}
	return raw
}

// prepareImportGroups 校验并规范化导入分组与条目，确保原分组顺序、名称、条目顺序与安全约束全部满足。
func prepareImportGroups(userID uint, rawGroups []importOverwriteGroup, urlRewriteMap map[string]string) ([]preparedImportGroup, int, error) {
	if len(rawGroups) == 0 {
		return nil, 0, errors.New("Import groups cannot be empty")
	}
	if len(rawGroups) > maxOverwriteGroups {
		return nil, 0, fmt.Errorf("Too many groups (max %d)", maxOverwriteGroups)
	}

	type indexedGroup struct {
		raw      importOverwriteGroup
		gt       string
		origSort int
		origIdx  int
	}
	buckets := map[string][]indexedGroup{
		"website": {},
		"webpage": {},
	}
	for gi, g := range rawGroups {
		gt := normalizeGroupType(g.GroupType)
		s := g.Sort
		if s <= 0 {
			s = 1<<30 + gi
		}
		buckets[gt] = append(buckets[gt], indexedGroup{
			raw:      g,
			gt:       gt,
			origSort: s,
			origIdx:  gi,
		})
	}

	ordered := make([]indexedGroup, 0, len(rawGroups))
	for _, gt := range []string{"website", "webpage"} {
		list := buckets[gt]
		sort.SliceStable(list, func(i, j int) bool {
			if list[i].origSort != list[j].origSort {
				return list[i].origSort < list[j].origSort
			}
			return list[i].origIdx < list[j].origIdx
		})
		for idx := range list {
			list[idx].origSort = idx + 1
			ordered = append(ordered, list[idx])
		}
	}

	prepared := make([]preparedImportGroup, 0, len(ordered))
	totalItems := 0
	for gi, entry := range ordered {
		g := entry.raw
		title := truncateRunes(strings.TrimSpace(g.Title), 200)
		if title == "" {
			return nil, 0, fmt.Errorf("Group #%d title is empty", gi+1)
		}
		grp := models.ItemIconGroup{
			Title:       title,
			Icon:        truncateRunes(strings.TrimSpace(g.Icon), 200),
			Description: truncateRunes(strings.TrimSpace(g.Description), 500),
			Sort:        entry.origSort,
			GroupType:   entry.gt,
			IsPrivate:   g.IsPrivate || g.PublicVisitHide,
			UserId:      userID,
		}
		if grp.Icon == "" {
			grp.Icon = "lucide:folder"
		}

		rawChildren := g.Items
		if len(rawChildren) == 0 {
			rawChildren = g.Children
		}

		type indexedChild struct {
			item     models.ItemIcon
			origSort int
			origIdx  int
		}
		childList := make([]indexedChild, 0, len(rawChildren))
		for ii, ch := range rawChildren {
			s := ch.Sort
			if s <= 0 {
				s = 99999
			}
			childList = append(childList, indexedChild{item: ch, origSort: s, origIdx: ii})
		}
		sort.SliceStable(childList, func(i, j int) bool {
			if childList[i].origSort != childList[j].origSort {
				return childList[i].origSort < childList[j].origSort
			}
			return childList[i].origIdx < childList[j].origIdx
		})

		items := make([]models.ItemIcon, 0, len(childList))
		for ii, ce := range childList {
			child := ce.item
			totalItems++
			if totalItems > maxOverwriteTotalItems {
				return nil, 0, fmt.Errorf("Too many total items (max %d)", maxOverwriteTotalItems)
			}
			cleanURL, okURL := sanitizeNavigationURL(child.Url)
			cleanLanURL, okLan := sanitizeNavigationURL(child.LanUrl)
			if !okURL || !okLan {
				return nil, 0, fmt.Errorf("Group %q item #%d has invalid URL scheme", title, ii+1)
			}
			child.Icon.NormalizeForSave()
			if len(urlRewriteMap) > 0 && child.Icon.Src != "" {
				child.Icon.Src = rewriteLocalAssetURL(child.Icon.Src, urlRewriteMap)
			}
			if child.Icon.ItemType == 3 && !isSafeIconSrc(child.Icon.Src) {
				child.Icon.Src = ""
			}
			item := models.ItemIcon{
				Title:       truncateRunes(strings.TrimSpace(child.Title), 200),
				Url:         cleanURL,
				UrlTitle:    truncateRunes(strings.TrimSpace(child.UrlTitle), maxUrlTitleRunes),
				LanUrl:      cleanLanURL,
				ExtraLinks:  child.ExtraLinks,
				Description: truncateRunes(strings.TrimSpace(child.Description), 1000),
				Note:        truncateRunes(child.Note, maxItemNoteRunes),
				OpenMethod:  child.OpenMethod,
				Sort:        ii + 1,
				Pinned:      child.Pinned,
				Icon:        child.Icon,
				UserId:      userID,
			}
			if item.OpenMethod != 1 && item.OpenMethod != 2 && item.OpenMethod != 3 {
				item.OpenMethod = 2
			}
			if len(item.ExtraLinks) == 0 && strings.TrimSpace(item.LanUrl) != "" {
				item.ExtraLinks = nil
			}
			if err := normalizeAndSerializeExtraLinks(&item); err != nil {
				return nil, 0, fmt.Errorf("Group %q item #%d: %v", title, ii+1, err)
			}
			iconBytes, err := json.Marshal(item.Icon)
			if err != nil || len(iconBytes) > maxIconConfigJSONBytes {
				return nil, 0, fmt.Errorf("Group %q item #%d has invalid icon config", title, ii+1)
			}
			if !isSafeIconSrc(item.Icon.Src) {
				return nil, 0, fmt.Errorf("Group %q item #%d has invalid icon src", title, ii+1)
			}
			item.IconJson = string(iconBytes)
			items = append(items, item)
		}
		prepared = append(prepared, preparedImportGroup{group: grp, items: items})
	}
	return prepared, totalItems, nil
}

type importSaveStats struct {
	Groups       int
	Items        int
	SkippedItems int
}

// extractItemDomainKey 提取站点的完整域名作为导入去重键：
//   - https://www.google.com、https://www.google.com/、https://www.google.com/adasdasfdsadf -> "www.google.com"
//   - http://WWW.GOOGLE.COM:80/foo、https://www.google.com:443/bar -> "www.google.com"
//   - https://mail.google.com/mail -> "mail.google.com"（保留完整子域名）
//   - http://192.168.3.21:3005/a 与 http://192.168.3.21:8080/b 保留非默认端口以避免误杀同 IP 不同端口服务
func extractItemDomainKey(rawURL string) string {
	s := strings.TrimSpace(rawURL)
	if s == "" {
		return ""
	}
	if strings.HasPrefix(s, "//") {
		s = "https:" + s
	} else if !strings.Contains(s, "://") {
		if strings.HasPrefix(s, "/") {
			return ""
		}
		s = "https://" + s
	}
	u, err := neturl.Parse(s)
	if err != nil {
		return ""
	}
	host := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(u.Hostname()), "."))
	if host == "" {
		return ""
	}
	port := strings.TrimSpace(u.Port())
	scheme := strings.ToLower(strings.TrimSpace(u.Scheme))
	if port == "" || (scheme == "http" && port == "80") || (scheme == "https" && port == "443") {
		return host
	}
	return net.JoinHostPort(host, port)
}

func savePreparedGroupsInTx(tx *gorm.DB, userID uint, mode string, prepared []preparedImportGroup) (importSaveStats, error) {
	var stats importSaveStats
	if mode == "overwrite" {
		if err := tx.Delete(&models.ItemIcon{}, "user_id = ?", userID).Error; err != nil {
			return stats, err
		}
		if err := tx.Delete(&models.ItemIconGroup{}, "user_id = ?", userID).Error; err != nil {
			return stats, err
		}
		for i := range prepared {
			if err := tx.Create(&prepared[i].group).Error; err != nil {
				return stats, err
			}
			stats.Groups++
			if len(prepared[i].items) == 0 {
				continue
			}
			gid := int(prepared[i].group.ID)
			for j := range prepared[i].items {
				prepared[i].items[j].ItemIconGroupId = gid
			}
			if err := tx.CreateInBatches(&prepared[i].items, 100).Error; err != nil {
				return stats, err
			}
			stats.Items += len(prepared[i].items)
		}
		return stats, nil
	}

	// 追加模式：
	// 1) 加载用户已有全部条目的完整域名集合，用于跳过已存在站点（同批导入也按完整域名去重）
	// 2) 复用同分类同名已有分组，避免重复导入产生同名重复分组；全部条目被跳过的分组不建空组
	seenDomains := make(map[string]struct{})
	var existingItemURLs []struct {
		Url             string
		ItemIconGroupId int
		Sort            int
	}
	if err := tx.Model(&models.ItemIcon{}).
		Select("url, item_icon_group_id, sort").
		Where("user_id = ?", userID).
		Scan(&existingItemURLs).Error; err != nil {
		return stats, err
	}
	maxItemSortByGroupID := make(map[uint]int)
	for _, row := range existingItemURLs {
		if dk := extractItemDomainKey(row.Url); dk != "" {
			seenDomains[dk] = struct{}{}
		}
		if row.ItemIconGroupId > 0 {
			gid := uint(row.ItemIconGroupId)
			if row.Sort > maxItemSortByGroupID[gid] {
				maxItemSortByGroupID[gid] = row.Sort
			}
		}
	}

	type existingGroupEntry struct {
		id          uint
		maxItemSort int
	}
	existingGroups := []models.ItemIconGroup{}
	if err := tx.Order("sort ASC, id ASC").Where("user_id = ?", userID).Find(&existingGroups).Error; err != nil {
		return stats, err
	}

	maxSortByType := map[string]int{
		"website": 0,
		"webpage": 0,
	}
	existingGroupByKey := make(map[string]*existingGroupEntry, len(existingGroups))
	for _, g := range existingGroups {
		gt := strings.TrimSpace(g.GroupType)
		if gt != "webpage" {
			gt = "website"
		}
		if g.Sort > maxSortByType[gt] {
			maxSortByType[gt] = g.Sort
		}
		gKey := gt + "\x00" + strings.ToLower(strings.TrimSpace(g.Title))
		if _, exists := existingGroupByKey[gKey]; !exists {
			existingGroupByKey[gKey] = &existingGroupEntry{
				id:          g.ID,
				maxItemSort: maxItemSortByGroupID[g.ID],
			}
		}
	}

	offsetByType := map[string]int{
		"website": 0,
		"webpage": 0,
	}
	touchedGroupIDs := make(map[uint]struct{})

	for i := range prepared {
		gt := prepared[i].group.GroupType
		if gt != "webpage" {
			gt = "website"
		}
		origItems := prepared[i].items
		kept := make([]models.ItemIcon, 0, len(origItems))
		for j := range origItems {
			dk := extractItemDomainKey(origItems[j].Url)
			if dk != "" {
				if _, dup := seenDomains[dk]; dup {
					stats.SkippedItems++
					continue
				}
				seenDomains[dk] = struct{}{}
			}
			kept = append(kept, origItems[j])
		}

		// 原分组含项目但全部因完整域名重复被跳过时，不创建空分组
		if len(origItems) > 0 && len(kept) == 0 {
			continue
		}

		gKey := gt + "\x00" + strings.ToLower(strings.TrimSpace(prepared[i].group.Title))
		if existing, ok := existingGroupByKey[gKey]; ok {
			if len(kept) == 0 {
				continue
			}
			gid := int(existing.id)
			for j := range kept {
				existing.maxItemSort++
				kept[j].ItemIconGroupId = gid
				kept[j].Sort = existing.maxItemSort
			}
			if err := tx.CreateInBatches(&kept, 100).Error; err != nil {
				return stats, err
			}
			stats.Items += len(kept)
			touchedGroupIDs[existing.id] = struct{}{}
			continue
		}

		offsetByType[gt]++
		prepared[i].group.Sort = maxSortByType[gt] + offsetByType[gt]
		if err := tx.Create(&prepared[i].group).Error; err != nil {
			return stats, err
		}
		entry := &existingGroupEntry{
			id:          prepared[i].group.ID,
			maxItemSort: 0,
		}
		existingGroupByKey[gKey] = entry
		touchedGroupIDs[prepared[i].group.ID] = struct{}{}

		if len(kept) == 0 {
			continue
		}
		gid := int(prepared[i].group.ID)
		for j := range kept {
			entry.maxItemSort++
			kept[j].ItemIconGroupId = gid
			kept[j].Sort = entry.maxItemSort
		}
		if err := tx.CreateInBatches(&kept, 100).Error; err != nil {
			return stats, err
		}
		stats.Items += len(kept)
	}
	stats.Groups = len(touchedGroupIDs)
	return stats, nil
}

// ImportAppend 在单一事务内原子执行追加导入：先全量校验所有分组与条目合法性，再按完整域名跳过已有站点，并将新项目按原分组顺序追加写入。
func (a *ItemIcon) ImportAppend(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 32*1024*1024)
	userInfo, _ := base.GetCurrentUserInfo(c)
	req := importOverwriteReq{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}
	prepared, _, err := prepareImportGroups(userInfo.ID, req.Groups, nil)
	if err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}

	unlock := lockGroupInit(userInfo.ID)
	defer unlock()

	var stats importSaveStats
	if txErr := global.Db.Transaction(func(tx *gorm.DB) error {
		var saveErr error
		stats, saveErr = savePreparedGroupsInTx(tx, userInfo.ID, "append", prepared)
		return saveErr
	}); txErr != nil {
		apiReturn.ErrorDatabase(c, txErr.Error())
		return
	}

	apiReturn.SuccessData(c, gin.H{
		"groups":       stats.Groups,
		"items":        stats.Items,
		"skippedItems": stats.SkippedItems,
	})
}

func computeManifestMD5(m backupManifest) string {
	b, err := json.Marshal(m)
	if err != nil {
		return ""
	}
	var obj map[string]any
	if err := json.Unmarshal(b, &obj); err != nil {
		return ""
	}
	delete(obj, "md5")
	cleaned, err := json.Marshal(obj)
	if err != nil {
		return ""
	}
	sum := md5.Sum(cleaned)
	return hex.EncodeToString(sum[:])
}

// ExportBackupZip 将当前用户的全部导航分组与条目、面板样式/背景配置以及本地图标和壁纸图片打包导出为 ZIP 压缩包。
func (a *ItemIcon) ExportBackupZip(c *gin.Context) {
	userInfo, _ := base.GetCurrentUserInfo(c)
	baseDir := backupUploadBaseDir()

	// 1. 读取全部分组与条目（先 website 后 webpage，保持前端展示顺序）
	exportGroups := make([]backupExportGroup, 0)
	iconAssetRefs := make([]string, 0)

	for _, gt := range []string{"website", "webpage"} {
		groups := []models.ItemIconGroup{}
		q := global.Db.Order("sort ASC, created_at ASC")
		if gt == "website" {
			q = q.Where("user_id = ? AND (group_type = ? OR group_type = '' OR group_type IS NULL)", userInfo.ID, gt)
		} else {
			q = q.Where("user_id = ? AND group_type = ?", userInfo.ID, gt)
		}
		if err := q.Find(&groups).Error; err != nil {
			apiReturn.ErrorDatabase(c, err.Error())
			return
		}
		if len(groups) == 0 {
			continue
		}
		groupIDs := make([]uint, 0, len(groups))
		for _, g := range groups {
			groupIDs = append(groupIDs, g.ID)
		}
		allItems := []models.ItemIcon{}
		if err := global.Db.
			Order("pinned DESC, sort ASC, created_at DESC").
			Where("user_id = ? AND item_icon_group_id IN ?", userInfo.ID, groupIDs).
			Find(&allItems).Error; err != nil {
			apiReturn.ErrorDatabase(c, err.Error())
			return
		}
		decodeItemIcons(allItems)
		itemsByGroup := make(map[int][]models.ItemIcon, len(groups))
		for _, it := range allItems {
			itemsByGroup[it.ItemIconGroupId] = append(itemsByGroup[it.ItemIconGroupId], it)
		}

		for gi, g := range groups {
			rawChildren := itemsByGroup[int(g.ID)]
			children := make([]backupExportItem, 0, len(rawChildren))
			for ii, it := range rawChildren {
				if strings.TrimSpace(it.Icon.Src) != "" {
					iconAssetRefs = append(iconAssetRefs, it.Icon.Src)
				}
				extraLinks := it.ExtraLinks
				if extraLinks == nil {
					extraLinks = []datatype.ItemExtraLink{}
				}
				openMethod := it.OpenMethod
				if openMethod != 1 && openMethod != 2 && openMethod != 3 {
					openMethod = 2
				}
				children = append(children, backupExportItem{
					Icon:        it.Icon,
					Sort:        ii + 1,
					Title:       it.Title,
					Url:         it.Url,
					UrlTitle:    it.UrlTitle,
					LanUrl:      it.LanUrl,
					ExtraLinks:  extraLinks,
					Description: it.Description,
					Note:        it.Note,
					OpenMethod:  openMethod,
					Pinned:      it.Pinned,
				})
			}
			exportGroups = append(exportGroups, backupExportGroup{
				Title:       g.Title,
				Icon:        g.Icon,
				Description: g.Description,
				Sort:        gi + 1,
				GroupType:   gt,
				IsPrivate:   g.IsPrivate,
				Children:    children,
			})
		}
	}

	// 2. 读取面板样式与背景图配置（UserConfig）
	var userCfgExport *backupUserConfig
	wallpaperAssetRefs := make([]string, 0, 2)
	var ucfg models.UserConfig
	if err := global.Db.Where("user_id = ?", userInfo.ID).First(&ucfg).Error; err == nil {
		var panelMap map[string]interface{}
		if trimmed := strings.TrimSpace(ucfg.PanelJson); trimmed != "" && trimmed != "null" {
			_ = json.Unmarshal([]byte(trimmed), &panelMap)
		}
		var searchMap map[string]interface{}
		if trimmed := strings.TrimSpace(ucfg.SearchEngineJson); trimmed != "" && trimmed != "null" {
			_ = json.Unmarshal([]byte(trimmed), &searchMap)
		}
		if len(panelMap) > 0 || len(searchMap) > 0 {
			userCfgExport = &backupUserConfig{
				Panel:        panelMap,
				SearchEngine: searchMap,
			}
		}
		if bg, ok := panelMap["backgroundImageSrc"].(string); ok && strings.TrimSpace(bg) != "" {
			wallpaperAssetRefs = append(wallpaperAssetRefs, bg)
		}
		if logo, ok := panelMap["logoImageSrc"].(string); ok && strings.TrimSpace(logo) != "" {
			iconAssetRefs = append(iconAssetRefs, logo)
		}
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		apiReturn.ErrorDatabase(c, err.Error())
		return
	}

	// 3. 汇总当前用户的本地上传图片与壁纸文件（严格限定在 uploadBaseDir 内）
	type packAsset struct {
		diskPath string
		meta     backupFileMeta
	}
	assets := make([]packAsset, 0)
	assetIdxByZipPath := make(map[string]int)
	addAsset := func(rawSrc, fileName, fileType string) {
		diskPath, relPosix, pubURL, ok := resolveLocalUploadFile(baseDir, rawSrc)
		if !ok {
			return
		}
		ext := strings.ToLower(path.Ext(relPosix))
		if _, allowed := backupAllowedImageExtSet[ext]; !allowed {
			return
		}
		ft := strings.ToLower(strings.TrimSpace(fileType))
		if ft != "icon" && ft != "wallpaper" {
			ft = ""
		}
		zipPath := "uploads/" + relPosix
		if idx, exists := assetIdxByZipPath[zipPath]; exists {
			if assets[idx].meta.FileType == "" && ft != "" {
				assets[idx].meta.FileType = ft
			}
			return
		}
		assetIdxByZipPath[zipPath] = len(assets)
		if strings.TrimSpace(fileName) == "" {
			fileName = path.Base(relPosix)
		}
		assets = append(assets, packAsset{
			diskPath: diskPath,
			meta: backupFileMeta{
				ZipPath:   zipPath,
				PublicUrl: pubURL,
				FileName:  truncateRunes(strings.TrimSpace(fileName), 255),
				Ext:       ext,
				FileType:  ft,
			},
		})
	}

	// 3a. 优先收集当前用户在 file 表登记的全部图标与壁纸素材
	userFiles := []models.File{}
	if err := global.Db.Order("created_at ASC").Where("user_id = ?", userInfo.ID).Find(&userFiles).Error; err != nil {
		apiReturn.ErrorDatabase(c, err.Error())
		return
	}
	for _, f := range userFiles {
		addAsset(f.Src, f.FileName, f.FileType)
	}
	// 3b. 补充卡片图标、桌面壁纸、顶部 Logo 引用的本地上传文件（覆盖种子库或未入 file 表的历史文件）
	for _, ref := range wallpaperAssetRefs {
		addAsset(ref, path.Base(ref), "wallpaper")
	}
	for _, ref := range iconAssetRefs {
		addAsset(ref, path.Base(ref), "icon")
	}

	fileMetas := make([]backupFileMeta, 0, len(assets))
	for _, a := range assets {
		fileMetas = append(fileMetas, a.meta)
	}

	now := time.Now()
	appVersion := strings.TrimSpace(c.Query("appVersion"))
	manifest := backupManifest{
		Version:    backupManifestVersion,
		Format:     backupFormatTag,
		AppName:    "Sun-Panel-Config",
		ExportTime: now.Format("2006-01-02 15:04:05"),
		AppVersion: appVersion,
		Icons:      exportGroups,
		UserConfig: userCfgExport,
		Files:      fileMetas,
	}
	manifest.MD5 = computeManifestMD5(manifest)
	manifestBytes, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		apiReturn.Error(c, "Failed to serialize backup manifest")
		return
	}

	// 4. 写入临时 ZIP 文件并流式返回，避免大壁纸备份占用过高内存
	tmpFile, err := os.CreateTemp("", "ange-panel-backup-*.zip")
	if err != nil {
		apiReturn.Error(c, "Failed to create backup archive")
		return
	}
	tmpPath := tmpFile.Name()
	defer func() {
		_ = tmpFile.Close()
		_ = os.Remove(tmpPath)
	}()

	zw := zip.NewWriter(tmpFile)

	// 4a. 写入 backup.json
	cfgHeader := &zip.FileHeader{
		Name:     "backup.json",
		Method:   zip.Deflate,
		Modified: now,
	}
	cfgWriter, err := zw.CreateHeader(cfgHeader)
	if err != nil {
		apiReturn.Error(c, "Failed to write backup manifest")
		return
	}
	if _, err := cfgWriter.Write(manifestBytes); err != nil {
		apiReturn.Error(c, "Failed to write backup manifest")
		return
	}

	// 4b. 写入图片文件（二进制压缩图使用 Store 提速，SVG 使用 Deflate）
	for _, asset := range assets {
		f, openErr := os.Open(asset.diskPath)
		if openErr != nil {
			continue
		}
		info, statErr := f.Stat()
		if statErr != nil || info.IsDir() {
			_ = f.Close()
			continue
		}
		method := zip.Store
		if asset.meta.Ext == ".svg" {
			method = zip.Deflate
		}
		hdr := &zip.FileHeader{
			Name:     asset.meta.ZipPath,
			Method:   method,
			Modified: info.ModTime(),
		}
		entryWriter, createErr := zw.CreateHeader(hdr)
		if createErr != nil {
			_ = f.Close()
			apiReturn.Error(c, "Failed to pack backup asset")
			return
		}
		if _, copyErr := io.Copy(entryWriter, f); copyErr != nil {
			_ = f.Close()
			apiReturn.Error(c, "Failed to write backup asset")
			return
		}
		_ = f.Close()
	}

	if err := zw.Close(); err != nil {
		apiReturn.Error(c, "Failed to finalize backup archive")
		return
	}
	if _, err := tmpFile.Seek(0, io.SeekStart); err != nil {
		apiReturn.Error(c, "Failed to read backup archive")
		return
	}
	stat, err := tmpFile.Stat()
	if err != nil {
		apiReturn.Error(c, "Failed to stat backup archive")
		return
	}

	downloadName := fmt.Sprintf("AnGePanel-Backup-%s.zip", now.Format("200601021504"))
	c.Header("Content-Type", "application/zip")
	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, downloadName))
	c.Header("Content-Length", fmt.Sprintf("%d", stat.Size()))
	c.Header("Cache-Control", "no-store")
	c.Status(http.StatusOK)
	_, _ = io.Copy(c.Writer, tmpFile)
}

func parseBoolFormValue(raw string, defaultVal bool) bool {
	s := strings.ToLower(strings.TrimSpace(raw))
	if s == "" {
		return defaultVal
	}
	return s == "true" || s == "1" || s == "yes"
}

func normalizeZipEntryPath(name string) (string, bool) {
	cleaned := strings.ReplaceAll(strings.TrimSpace(name), "\\", "/")
	if cleaned == "" || strings.HasPrefix(cleaned, "/") || strings.Contains(cleaned, "\x00") {
		return "", false
	}
	cleaned = path.Clean(cleaned)
	if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") || strings.Contains(cleaned, "/../") {
		return "", false
	}
	return cleaned, true
}

func readZipFileLimited(zf *zip.File, limit int64) ([]byte, error) {
	rc, err := zf.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	data, err := io.ReadAll(io.LimitReader(rc, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("file %q exceeds size limit", zf.Name)
	}
	return data, nil
}

func validateAndRewriteUserConfig(cfg *backupUserConfig, urlRewriteMap map[string]string) (panelJSON string, hasPanel bool, searchJSON string, hasSearch bool, err error) {
	if cfg == nil {
		return "", false, "", false, nil
	}
	if cfg.Panel != nil {
		cloned := make(map[string]interface{}, len(cfg.Panel))
		for k, v := range cfg.Panel {
			cloned[k] = v
		}
		for _, key := range []string{"backgroundImageSrc", "logoImageSrc"} {
			if rawVal, exists := cloned[key]; exists && rawVal != nil {
				rawStr, ok := rawVal.(string)
				if !ok {
					return "", false, "", false, fmt.Errorf("invalid %s in panel config", key)
				}
				rewritten := rewriteLocalAssetURL(strings.TrimSpace(rawStr), urlRewriteMap)
				if rewritten != "" && !isSafeIconSrc(rewritten) {
					return "", false, "", false, fmt.Errorf("unsafe %s in panel config", key)
				}
				cloned[key] = rewritten
			}
		}
		pb, marshalErr := json.Marshal(cloned)
		if marshalErr != nil || len(pb) > maxBackupUserConfigJSONBytes {
			return "", false, "", false, errors.New("panel config is invalid or too large")
		}
		panelJSON = string(pb)
		hasPanel = true
	}
	if cfg.SearchEngine != nil {
		sb, marshalErr := json.Marshal(cfg.SearchEngine)
		if marshalErr != nil || len(sb) > maxBackupUserConfigJSONBytes {
			return "", false, "", false, errors.New("searchEngine config is invalid or too large")
		}
		searchJSON = string(sb)
		hasSearch = true
	}
	return panelJSON, hasPanel, searchJSON, hasSearch, nil
}

// ImportBackupZip 接收本面板导出的 ZIP 备份包（也兼容手动打包的原 Sun-Panel JSON + uploads/），安全校验后还原图片、分组条目与面板背景样式。
func (a *ItemIcon) ImportBackupZip(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBackupZipUploadBytes)
	userInfo, _ := base.GetCurrentUserInfo(c)

	mode := strings.ToLower(strings.TrimSpace(c.PostForm("mode")))
	if mode != "overwrite" {
		mode = "append"
	}
	importIconsFlag := parseBoolFormValue(c.PostForm("importIcons"), true)
	importStyleFlag := parseBoolFormValue(c.PostForm("importStyle"), true)
	if !importIconsFlag && !importStyleFlag {
		apiReturn.ErrorParamFomat(c, "Nothing selected to import")
		return
	}

	fh, err := c.FormFile("file")
	if err != nil {
		apiReturn.ErrorParamFomat(c, "Backup archive file is required")
		return
	}
	if fh.Size <= 0 || fh.Size > maxBackupZipUploadBytes {
		apiReturn.ErrorParamFomat(c, "Backup archive size exceeds limit")
		return
	}

	// 将上传 ZIP 暂存至临时文件，避免整包驻留内存
	tmpFile, err := os.CreateTemp("", "ange-panel-import-*.zip")
	if err != nil {
		apiReturn.Error(c, "Failed to store uploaded archive")
		return
	}
	tmpPath := tmpFile.Name()
	defer func() {
		_ = tmpFile.Close()
		_ = os.Remove(tmpPath)
	}()

	srcFile, err := fh.Open()
	if err != nil {
		apiReturn.ErrorParamFomat(c, "Failed to read uploaded archive")
		return
	}
	if _, err := io.Copy(tmpFile, io.LimitReader(srcFile, maxBackupZipUploadBytes+1)); err != nil {
		_ = srcFile.Close()
		apiReturn.Error(c, "Failed to buffer uploaded archive")
		return
	}
	_ = srcFile.Close()
	if err := tmpFile.Close(); err != nil {
		apiReturn.Error(c, "Failed to finalize uploaded archive")
		return
	}

	zr, err := zip.OpenReader(tmpPath)
	if err != nil {
		apiReturn.ErrorParamFomat(c, "Invalid ZIP backup archive")
		return
	}
	defer zr.Close()

	if len(zr.File) > maxBackupZipEntries {
		apiReturn.ErrorParamFomat(c, fmt.Sprintf("Too many entries in archive (max %d)", maxBackupZipEntries))
		return
	}

	// 1. 定位配置文件与本地图片条目，同时执行总解压体积防护（防 Zip Bomb）
	var configEntry *zip.File
	type assetZipEntry struct {
		zf      *zip.File
		zipPath string
		ext     string
	}
	assetEntries := make([]assetZipEntry, 0)
	var totalDeclaredBytes uint64

	for _, zf := range zr.File {
		if zf.FileInfo().IsDir() {
			continue
		}
		if zf.Mode()&os.ModeSymlink != 0 {
			apiReturn.ErrorParamFomat(c, "Archive contains forbidden symlink")
			return
		}
		cleanName, ok := normalizeZipEntryPath(zf.Name)
		if !ok {
			apiReturn.ErrorParamFomat(c, fmt.Sprintf("Archive contains unsafe path %q", zf.Name))
			return
		}
		// 跳过 macOS 打包附带的元数据目录
		if strings.HasPrefix(cleanName, "__MACOSX/") || path.Base(cleanName) == ".DS_Store" {
			continue
		}

		totalDeclaredBytes += zf.UncompressedSize64
		if totalDeclaredBytes > maxBackupZipTotalUncompressedBytes {
			apiReturn.ErrorParamFomat(c, "Archive uncompressed size exceeds limit")
			return
		}

		if cleanName == "backup.json" {
			configEntry = zf
			continue
		}
		// 兼容根目录仅含单个 *.sun-panel.json / *.json（手工打包原 Sun-Panel 备份）
		if configEntry == nil && !strings.Contains(cleanName, "/") && strings.HasSuffix(strings.ToLower(cleanName), ".json") {
			configEntry = zf
			continue
		}

		if strings.HasPrefix(cleanName, "uploads/") {
			ext := strings.ToLower(path.Ext(cleanName))
			if _, allowed := backupAllowedImageExtSet[ext]; !allowed {
				apiReturn.ErrorParamFomat(c, fmt.Sprintf("Archive contains unsupported file type %q", cleanName))
				return
			}
			assetEntries = append(assetEntries, assetZipEntry{
				zf:      zf,
				zipPath: cleanName,
				ext:     ext,
			})
		}
	}

	if configEntry == nil {
		apiReturn.ErrorParamFomat(c, "Backup archive does not contain backup.json")
		return
	}

	cfgBytes, err := readZipFileLimited(configEntry, maxBackupConfigJSONBytes)
	if err != nil {
		apiReturn.ErrorParamFomat(c, "Failed to read backup configuration")
		return
	}
	cfgText := strings.TrimPrefix(string(cfgBytes), "\uFEFF")

	var manifest backupImportManifest
	if err := json.Unmarshal([]byte(cfgText), &manifest); err != nil {
		apiReturn.ErrorParamFomat(c, "Invalid backup configuration JSON")
		return
	}
	if strings.TrimSpace(manifest.Format) != backupFormatTag && strings.TrimSpace(manifest.AppName) == "" {
		apiReturn.ErrorParamFomat(c, "Unrecognized backup configuration format")
		return
	}

	// 建立 manifest.Files 的元信息索引（原始文件名、fileType、publicUrl）
	fileMetaByZipPath := make(map[string]backupFileMeta, len(manifest.Files))
	for _, fm := range manifest.Files {
		if norm, ok := normalizeZipEntryPath(fm.ZipPath); ok {
			fileMetaByZipPath[norm] = fm
		}
	}

	// 2. 全量读取并严格校验所有图片素材内容（在写入任何磁盘与数据库前先拦截恶意文件）
	type validatedAsset struct {
		zipPath     string
		oldPubURL   string
		origName    string
		ext         string
		fileType    string
		data        []byte
		sha256Short string
	}
	validatedAssets := make([]validatedAsset, 0, len(assetEntries))
	var actualReadBytes int64
	for _, ae := range assetEntries {
		limit := int64(maxBackupAssetFileBytes)
		if ae.ext == ".svg" {
			limit = maxBackupSVGFileBytes
		}
		data, readErr := readZipFileLimited(ae.zf, limit)
		if readErr != nil {
			apiReturn.ErrorParamFomat(c, fmt.Sprintf("Asset %q exceeds size limit", ae.zipPath))
			return
		}
		actualReadBytes += int64(len(data))
		if actualReadBytes > maxBackupZipTotalUncompressedBytes {
			apiReturn.ErrorParamFomat(c, "Archive total content exceeds size limit")
			return
		}
		if err := validateBackupImageBytes(ae.ext, data); err != nil {
			apiReturn.ErrorParamFomat(c, fmt.Sprintf("Asset %q is invalid: %v", ae.zipPath, err))
			return
		}
		sum := sha256.Sum256(data)
		meta := fileMetaByZipPath[ae.zipPath]
		origName := strings.TrimSpace(meta.FileName)
		if origName == "" {
			origName = path.Base(ae.zipPath)
		}
		oldPub := strings.TrimSpace(meta.PublicUrl)
		if oldPub == "" {
			oldPub = "/" + ae.zipPath
		}
		ft := strings.ToLower(strings.TrimSpace(meta.FileType))
		if ft != "icon" && ft != "wallpaper" {
			ft = ""
		}
		validatedAssets = append(validatedAssets, validatedAsset{
			zipPath:     ae.zipPath,
			oldPubURL:   oldPub,
			origName:    truncateRunes(origName, 255),
			ext:         ae.ext,
			fileType:    ft,
			data:        data,
			sha256Short: hex.EncodeToString(sum[:6]),
		})
	}

	// 3. 查询当前用户已存在的 file 表记录（用于同实例复用与去重，严防跨用户覆写）
	baseDir := backupUploadBaseDir()
	mountPrefix := backupUploadMountPrefix(baseDir)

	existingUserFiles := []models.File{}
	if err := global.Db.Where("user_id = ?", userInfo.ID).Find(&existingUserFiles).Error; err != nil {
		apiReturn.ErrorDatabase(c, err.Error())
		return
	}
	existingByPub := make(map[string]models.File, len(existingUserFiles))
	existingByStored := make(map[string]models.File, len(existingUserFiles))
	for _, ef := range existingUserFiles {
		existingByStored[ef.Src] = ef
		if pub := backupNormalizeLocalKey(ef.Src); pub != "" {
			existingByPub[pub] = ef
		}
	}

	// 4. 将素材落盘至当前用户隔离目录（保留原始文件名前缀以兼容暗色单色图标自动反白），记录新写入路径便于失败回滚
	urlRewriteMap := make(map[string]string, len(validatedAssets)*2)
	newFileRecords := make([]models.File, 0, len(validatedAssets))
	writtenDiskPaths := make([]string, 0, len(validatedAssets))
	seenNewStored := make(map[string]struct{})
	restoredFileCount := 0

	cleanupWritten := func() {
		for _, p := range writtenDiskPaths {
			_ = os.Remove(p)
		}
	}

	for _, va := range validatedAssets {
		// 先尝试复用同用户已有的同内容文件
		oldKey := backupNormalizeLocalKey(va.oldPubURL)
		zipKey := "/" + va.zipPath

		var finalStoredPath, finalPubURL string
		if ef, ok := existingByPub[oldKey]; ok && backupIsPathWithinBaseDir(baseDir, ef.Src) {
			if existingBytes, rErr := os.ReadFile(ef.Src); rErr == nil {
				sum := sha256.Sum256(existingBytes)
				if hex.EncodeToString(sum[:6]) == va.sha256Short {
					finalStoredPath = ef.Src
					finalPubURL = igoutuPublicURL(ef.Src)
				}
			}
		}

		if finalStoredPath == "" {
			safeName := sanitizeBackupBasename(path.Base(va.zipPath), va.ext)
			relUnderBase := filepath.Join("backup", fmt.Sprintf("u%d", userInfo.ID), va.sha256Short, safeName)
			targetDiskPath := filepath.Join(baseDir, relUnderBase)
			if !backupIsPathWithinBaseDir(baseDir, targetDiskPath) {
				cleanupWritten()
				apiReturn.ErrorParamFomat(c, "Resolved asset path is out of upload root")
				return
			}
			// 若目标路径尚不存在才写入磁盘；若内容哈希路径已存在直接复用
			if _, statErr := os.Stat(targetDiskPath); os.IsNotExist(statErr) {
				if err := writeFileAtomic(targetDiskPath, va.data); err != nil {
					cleanupWritten()
					apiReturn.Error(c, "Failed to save restored image asset")
					return
				}
				writtenDiskPaths = append(writtenDiskPaths, targetDiskPath)
			}
			finalStoredPath = targetDiskPath
			finalPubURL = strings.TrimRight(mountPrefix, "/") + "/" + filepath.ToSlash(relUnderBase)
		}

		restoredFileCount++
		if va.oldPubURL != "" {
			urlRewriteMap[va.oldPubURL] = finalPubURL
		}
		if oldKey != "" {
			urlRewriteMap[oldKey] = finalPubURL
		}
		urlRewriteMap[zipKey] = finalPubURL
		urlRewriteMap["./"+va.zipPath] = finalPubURL
		urlRewriteMap[va.zipPath] = finalPubURL

		if _, existsDB := existingByStored[finalStoredPath]; !existsDB {
			if _, existsBatch := seenNewStored[finalStoredPath]; !existsBatch {
				seenNewStored[finalStoredPath] = struct{}{}
				newFileRecords = append(newFileRecords, models.File{
					UserId:   userInfo.ID,
					Src:      finalStoredPath,
					FileName: va.origName,
					Ext:      va.ext,
					FileType: va.fileType,
				})
			}
		}
	}

	// 5. 预校验分组条目与样式配置（路径均已通过 urlRewriteMap 重写为新落盘地址）
	var preparedGroups []preparedImportGroup
	if importIconsFlag && len(manifest.Icons) > 0 {
		var prepErr error
		preparedGroups, _, prepErr = prepareImportGroups(userInfo.ID, manifest.Icons, urlRewriteMap)
		if prepErr != nil {
			cleanupWritten()
			apiReturn.ErrorParamFomat(c, prepErr.Error())
			return
		}
	}

	var (
		panelJSON     string
		hasPanel      bool
		searchJSON    string
		hasSearch     bool
		styleRestored bool
	)
	if importStyleFlag && manifest.UserConfig != nil {
		var cfgErr error
		panelJSON, hasPanel, searchJSON, hasSearch, cfgErr = validateAndRewriteUserConfig(manifest.UserConfig, urlRewriteMap)
		if cfgErr != nil {
			cleanupWritten()
			apiReturn.ErrorParamFomat(c, cfgErr.Error())
			return
		}
	}

	if len(preparedGroups) == 0 && !hasPanel && !hasSearch && len(newFileRecords) == 0 {
		cleanupWritten()
		apiReturn.ErrorParamFomat(c, "Backup archive has no importable data")
		return
	}

	// 6. 单事务原子落库：注册文件记录 + 写入分组条目 + 还原面板样式与背景
	unlock := lockGroupInit(userInfo.ID)
	defer unlock()

	var saveStats importSaveStats
	txErr := global.Db.Transaction(func(tx *gorm.DB) error {
		if len(newFileRecords) > 0 {
			if err := tx.CreateInBatches(&newFileRecords, 100).Error; err != nil {
				return err
			}
		}
		if len(preparedGroups) > 0 {
			var saveErr error
			saveStats, saveErr = savePreparedGroupsInTx(tx, userInfo.ID, mode, preparedGroups)
			if saveErr != nil {
				return saveErr
			}
		}
		if hasPanel || hasSearch {
			var existingCfg models.UserConfig
			findErr := tx.Where("user_id = ?", userInfo.ID).First(&existingCfg).Error
			if errors.Is(findErr, gorm.ErrRecordNotFound) {
				rec := models.UserConfig{
					UserId:           userInfo.ID,
					PanelJson:        "{}",
					SearchEngineJson: "{}",
				}
				if hasPanel {
					rec.PanelJson = panelJSON
				}
				if hasSearch {
					rec.SearchEngineJson = searchJSON
				}
				if err := tx.Create(&rec).Error; err != nil {
					return err
				}
			} else if findErr != nil {
				return findErr
			} else {
				updates := map[string]interface{}{}
				if hasPanel {
					updates["panel_json"] = panelJSON
				}
				if hasSearch {
					updates["search_engine_json"] = searchJSON
				}
				if err := tx.Model(&models.UserConfig{}).Where("user_id = ?", userInfo.ID).Updates(updates).Error; err != nil {
					return err
				}
			}
			styleRestored = true
		}
		return nil
	})
	if txErr != nil {
		cleanupWritten()
		apiReturn.ErrorDatabase(c, txErr.Error())
		return
	}

	apiReturn.SuccessData(c, gin.H{
		"groups":        saveStats.Groups,
		"items":         saveStats.Items,
		"skippedItems":  saveStats.SkippedItems,
		"files":         restoredFileCount,
		"styleRestored": styleRestored,
	})
}
