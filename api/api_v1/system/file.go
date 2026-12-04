package system

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sun-panel/api/api_v1/common/apiData/commonApiStructs"
	"sun-panel/api/api_v1/common/apiReturn"
	"sun-panel/api/api_v1/common/base"
	"sun-panel/global"
	"sun-panel/lib/cmn"
	"sun-panel/lib/siteFavicon"
	"sun-panel/models"
	"sun-panel/models/datatype"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"gorm.io/gorm"
)

const (
	maxUploadImageBytes     = 10 * 1024 * 1024
	maxUploadSingleReqBytes = maxUploadImageBytes + 512*1024
	maxUploadBatchFiles     = 20
	maxUploadBatchReqBytes  = 32 * 1024 * 1024
)

var allowedImageExts = []string{
	".png",
	".jpg",
	".gif",
	".jpeg",
	".webp",
	".svg",
	".ico",
}

type FileApi struct{}

func getUploadBaseDir() string {
	dir := strings.TrimRight(strings.TrimSpace(global.Config.GetValueString("base", "source_path")), "/")
	if dir == "" {
		return "./uploads"
	}
	return dir
}

func randomUploadName() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return cmn.Md5(fmt.Sprintf("%d", time.Now().UnixNano()))
	}
	return hex.EncodeToString(b)
}

func publicURLFromStoredPath(src string) string {
	s := strings.TrimSpace(src)
	if s == "" {
		return ""
	}
	if strings.HasPrefix(s, "./") {
		return s[1:]
	}
	if strings.HasPrefix(s, "/") {
		return s
	}
	return "/" + s
}

func resolvePathWithAncestors(absPath string) string {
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

func isPathWithinBaseDir(baseDir, target string) bool {
	if strings.TrimSpace(baseDir) == "" || strings.TrimSpace(target) == "" {
		return false
	}
	absBase, err1 := filepath.Abs(baseDir)
	absTarget, err2 := filepath.Abs(target)
	if err1 != nil || err2 != nil {
		return false
	}
	absBase = resolvePathWithAncestors(absBase)
	absTarget = resolvePathWithAncestors(absTarget)

	rel, err := filepath.Rel(absBase, absTarget)
	if err != nil {
		return false
	}
	return rel != "." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && rel != ".."
}

func validateUploadedImageHeader(fh *multipart.FileHeader, ext string) error {
	f, err := fh.Open()
	if err != nil {
		return err
	}
	defer f.Close()

	// SVG 需要完整读取以验证安全性（且上限 1MB 防止恶意大 XML）
	if ext == ".svg" {
		const maxSVGBytes = 1024 * 1024
		if fh.Size > maxSVGBytes {
			return errors.New("SVG 文件过大")
		}
		data, err := io.ReadAll(io.LimitReader(f, maxSVGBytes+1))
		if err != nil {
			return err
		}
		if len(data) > maxSVGBytes || !siteFavicon.IsSafeSVGContent(data) {
			return errors.New("SVG 内容不合法或包含不安全脚本")
		}
		return nil
	}

	header := make([]byte, 512)
	n, err := io.ReadFull(f, header)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		return err
	}
	sample := header[:n]
	if len(sample) == 0 {
		return errors.New("empty file")
	}

	sniff := strings.ToLower(http.DetectContentType(sample))
	switch ext {
	case ".png":
		if sniff != "image/png" {
			return errors.New("invalid png file")
		}
	case ".jpg", ".jpeg":
		if sniff != "image/jpeg" {
			return errors.New("invalid jpeg file")
		}
	case ".gif":
		if sniff != "image/gif" {
			return errors.New("invalid gif file")
		}
	case ".webp":
		if sniff != "image/webp" {
			return errors.New("invalid webp file")
		}
	case ".ico":
		isICO := len(sample) >= 4 && sample[0] == 0x00 && sample[1] == 0x00 && sample[2] == 0x01 && sample[3] == 0x00
		if !isICO && sniff != "image/png" && sniff != "image/x-icon" && sniff != "image/vnd.microsoft.icon" {
			return errors.New("invalid ico file")
		}
	default:
		return errors.New("unsupported file extension")
	}
	return nil
}

// buildIconUsageMap 扫描当前用户的 ItemIcon，返回本地图标公开路径 -> 被引用站点标题列表
func buildIconUsageMap(db *gorm.DB, userID uint) map[string][]string {
	usage := make(map[string][]string)
	if db == nil {
		return usage
	}
	var items []models.ItemIcon
	if err := db.Select("title, icon_json").Where("user_id = ?", userID).Find(&items).Error; err != nil {
		return usage
	}
	for _, it := range items {
		if strings.TrimSpace(it.IconJson) == "" {
			continue
		}
		var info datatype.ItemIconIconInfo
		if err := json.Unmarshal([]byte(it.IconJson), &info); err != nil {
			continue
		}
		src := strings.TrimSpace(info.Src)
		if src == "" {
			continue
		}
		if strings.HasPrefix(src, "http://") || strings.HasPrefix(src, "https://") {
			continue
		}
		key := publicURLFromStoredPath(src)
		title := strings.TrimSpace(it.Title)
		if title == "" {
			title = "未命名站点"
		}
		usage[key] = append(usage[key], title)
	}
	return usage
}

func (a *FileApi) UploadImg(c *gin.Context) {
	userInfo, _ := base.GetCurrentUserInfo(c)
	configUpload := getUploadBaseDir()
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxUploadSingleReqBytes)

	f, err := c.FormFile("imgfile")
	if err != nil {
		apiReturn.ErrorByCode(c, 1300)
		return
	}
	if f.Size <= 0 || f.Size > maxUploadImageBytes {
		apiReturn.Error(c, "文件大小超出限制（最大 10MB）")
		return
	}
	fileExt := strings.ToLower(path.Ext(f.Filename))
	if !cmn.InArray(allowedImageExts, fileExt) {
		apiReturn.ErrorByCode(c, 1301)
		return
	}
	if err := validateUploadedImageHeader(f, fileExt); err != nil {
		apiReturn.ErrorByCode(c, 1301)
		return
	}

	fileName := randomUploadName()
	fildDir := fmt.Sprintf("%s/%d/%d/%d/", configUpload, time.Now().Year(), time.Now().Month(), time.Now().Day())
	if err := os.MkdirAll(fildDir, 0755); err != nil {
		apiReturn.ErrorByCode(c, 1300)
		return
	}
	filePath := fmt.Sprintf("%s%s%s", fildDir, fileName, fileExt)
	if err := c.SaveUploadedFile(f, filePath); err != nil {
		apiReturn.ErrorByCode(c, 1300)
		return
	}

	fileType := strings.ToLower(strings.TrimSpace(c.Query("fileType")))
	if fileType != "icon" && fileType != "wallpaper" {
		fileType = ""
	}

	mFile := models.File{}
	saved, err := mFile.AddFile(userInfo.ID, f.Filename, fileExt, filePath, fileType)
	if err != nil {
		_ = os.Remove(filePath)
		apiReturn.ErrorDatabase(c, err.Error())
		return
	}
	apiReturn.SuccessData(c, gin.H{
		"id":       saved.ID,
		"imageUrl": publicURLFromStoredPath(filePath),
		"fileType": fileType,
	})
}

func (a *FileApi) UploadFiles(c *gin.Context) {
	userInfo, _ := base.GetCurrentUserInfo(c)
	configUpload := getUploadBaseDir()
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxUploadBatchReqBytes)

	form, err := c.MultipartForm()
	if err != nil {
		apiReturn.ErrorByCode(c, 1300)
		return
	}
	files := form.File["files[]"]
	if len(files) > maxUploadBatchFiles {
		apiReturn.Error(c, fmt.Sprintf("单次最多上传 %d 个文件", maxUploadBatchFiles))
		return
	}
	errFiles := []string{}
	succMap := map[string]string{}
	for _, f := range files {
		fileExt := strings.ToLower(path.Ext(f.Filename))
		if !cmn.InArray(allowedImageExts, fileExt) || f.Size <= 0 || f.Size > maxUploadImageBytes {
			errFiles = append(errFiles, f.Filename)
			continue
		}
		if err := validateUploadedImageHeader(f, fileExt); err != nil {
			errFiles = append(errFiles, f.Filename)
			continue
		}
		fileName := randomUploadName()
		fildDir := fmt.Sprintf("%s/%d/%d/%d/", configUpload, time.Now().Year(), time.Now().Month(), time.Now().Day())
		if err := os.MkdirAll(fildDir, 0755); err != nil {
			errFiles = append(errFiles, f.Filename)
			continue
		}
		filePath := fmt.Sprintf("%s%s%s", fildDir, fileName, fileExt)
		if c.SaveUploadedFile(f, filePath) != nil {
			errFiles = append(errFiles, f.Filename)
		} else {
			mFile := models.File{}
			if _, err := mFile.AddFile(userInfo.ID, f.Filename, fileExt, filePath, ""); err != nil {
				_ = os.Remove(filePath)
				errFiles = append(errFiles, f.Filename)
				continue
			}
			succMap[f.Filename] = publicURLFromStoredPath(filePath)
		}
	}

	apiReturn.SuccessData(c, gin.H{
		"succMap":  succMap,
		"errFiles": errFiles,
	})
}

type getListReq struct {
	FileType string `json:"fileType"`
}

func (a *FileApi) GetList(c *gin.Context) {
	req := getListReq{}
	_ = c.ShouldBindJSON(&req)

	list := []models.File{}
	userInfo, _ := base.GetCurrentUserInfo(c)
	var count int64

	db := global.Db.Order("created_at desc").Model(&models.File{})
	db = db.Where("user_id=?", userInfo.ID)
	ft := strings.ToLower(strings.TrimSpace(req.FileType))
	if ft == "icon" || ft == "wallpaper" {
		db = db.Where("file_type=?", ft)
	}

	if err := db.Count(&count).Find(&list).Error; err != nil {
		apiReturn.ErrorDatabase(c, err.Error())
		return
	}

	usageMap := buildIconUsageMap(global.Db, userInfo.ID)

	data := make([]map[string]interface{}, 0, len(list))
	for _, v := range list {
		publicURL := publicURLFromStoredPath(v.Src)
		refs := usageMap[publicURL]
		if refs == nil {
			refs = []string{}
		}
		data = append(data, map[string]interface{}{
			"src":        publicURL,
			"fileName":   v.FileName,
			"id":         v.ID,
			"createTime": v.CreatedAt,
			"updateTime": v.UpdatedAt,
			"path":       v.Src,
			"fileType":   v.FileType,
			"inUse":      len(refs) > 0,
			"refCount":   len(refs),
			"refs":       refs,
		})
	}
	apiReturn.SuccessListData(c, data, count)
}

var errFileInUse = errors.New("file is in use")

type fileInUseError struct {
	message string
}

func (e *fileInUseError) Error() string { return e.message }

func (a *FileApi) Deletes(c *gin.Context) {
	req := commonApiStructs.RequestDeleteIds[uint]{}
	userInfo, _ := base.GetCurrentUserInfo(c)
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}
	if len(req.Ids) == 0 {
		apiReturn.Success(c)
		return
	}

	var filesToRemove []models.File
	txErr := global.Db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Order("created_at desc").Find(&filesToRemove, "user_id=? AND id in ?", userInfo.ID, req.Ids).Error; err != nil {
			return err
		}

		// 在事务内校验所有文件（含 file_type 为空的历史图标）是否被任何 ItemIcon 引用
		usageMap := buildIconUsageMap(tx, userInfo.ID)
		for _, f := range filesToRemove {
			pub := publicURLFromStoredPath(f.Src)
			if refs := usageMap[pub]; len(refs) > 0 {
				shown := refs
				suffix := ""
				if len(refs) > 3 {
					shown = refs[:3]
					suffix = fmt.Sprintf(" 等 %d 处", len(refs))
				}
				return &fileInUseError{
					message: fmt.Sprintf("该图标正在使用中（%s%s），请先更换对应图标后再删除", strings.Join(shown, "、"), suffix),
				}
			}
		}

		return tx.Delete(&models.File{}, "user_id=? AND id in ?", userInfo.ID, req.Ids).Error
	})

	if txErr != nil {
		var inUseErr *fileInUseError
		if errors.As(txErr, &inUseErr) {
			apiReturn.Error(c, inUseErr.message)
			return
		}
		apiReturn.ErrorDatabase(c, txErr.Error())
		return
	}

	configUpload := getUploadBaseDir()
	for _, v := range filesToRemove {
		if isPathWithinBaseDir(configUpload, v.Src) {
			_ = os.Remove(v.Src)
		}
	}

	apiReturn.Success(c)
}
