package panel

import (
	"errors"
	"strings"
	"sun-panel/api/api_v1/common/apiData/commonApiStructs"
	"sun-panel/api/api_v1/common/apiReturn"
	"sun-panel/api/api_v1/common/base"
	"sun-panel/global"
	"sun-panel/models"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"gorm.io/gorm"
)

type ItemIconGroup struct {
}

type getListRequest struct {
	GroupType string `json:"groupType"`
}

type itemIconGroupEditRequest struct {
	ID          uint   `json:"id"`
	Icon        string `json:"icon"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Sort        int    `json:"sort"`
	GroupType   string `json:"groupType"`
	IsPrivate   *bool  `json:"isPrivate"`
}

var groupInitLockPool keyedLockPool[uint]

func lockGroupInit(userID uint) func() {
	return groupInitLockPool.Lock(userID)
}

func normalizeGroupType(groupType string) string {
	groupType = strings.TrimSpace(strings.ToLower(groupType))
	if groupType == "webpage" {
		return "webpage"
	}
	return "website"
}

func queryUserGroups(db *gorm.DB, userID uint, rawGroupType string, onlyPublic bool) ([]models.ItemIconGroup, error) {
	groups := []models.ItemIconGroup{}
	query := db.Order("sort ASC, created_at ASC").Where("user_id=?", userID)
	if strings.TrimSpace(rawGroupType) != "" {
		query = query.Where("group_type=?", normalizeGroupType(rawGroupType))
	}
	if onlyPublic {
		// 兼容历史库迁移后可能为 NULL 的存量记录，未显式设为私有的分组均视为共享
		query = query.Where("(is_private = ? OR is_private IS NULL)", false)
	}
	if err := query.Find(&groups).Error; err != nil {
		return nil, err
	}
	return groups, nil
}

// fetchOrInitUserGroups 读优先查询分组：正常情况下零写事务，仅当存在遗留空 group_type 或缺失默认分组且非只读时才进入写事务
func fetchOrInitUserGroups(db *gorm.DB, userID uint, rawGroupType string, readOnly bool) ([]models.ItemIconGroup, error) {
	var emptyTypeCount int64
	if err := db.Model(&models.ItemIconGroup{}).
		Where("user_id=? AND (group_type='' OR group_type IS NULL)", userID).
		Count(&emptyTypeCount).Error; err != nil {
		return nil, err
	}

	if emptyTypeCount == 0 {
		groups, err := queryUserGroups(db, userID, rawGroupType, readOnly)
		if err != nil {
			return nil, err
		}
		if len(groups) > 0 || readOnly {
			return groups, nil
		}
	} else if readOnly {
		return queryUserGroups(db, userID, rawGroupType, true)
	}

	unlock := lockGroupInit(userID)
	defer unlock()

	groupType := normalizeGroupType(rawGroupType)
	groups := []models.ItemIconGroup{}
	err := db.Transaction(func(tx *gorm.DB) error {
		// 兼容旧数据：仅在确实存在空 group_type 时执行一次迁移更新
		if emptyTypeCount > 0 {
			if err := tx.Model(&models.ItemIconGroup{}).
				Where("user_id=? AND (group_type='' OR group_type IS NULL)", userID).
				Update("group_type", "website").Error; err != nil {
				return err
			}
		}

		var err error
		groups, err = queryUserGroups(tx, userID, rawGroupType, false)
		if err != nil {
			return err
		}

		// Double-Check 分组为空时自动创建默认分组
		if len(groups) == 0 {
			if strings.TrimSpace(rawGroupType) == "" {
				websiteGroup := models.ItemIconGroup{
					Title:     "网站",
					UserId:    userID,
					Icon:      "material-symbols:language",
					Sort:      1,
					GroupType: "website",
				}
				if err := tx.Create(&websiteGroup).Error; err != nil {
					return err
				}

				webPageGroup := models.ItemIconGroup{
					Title:     "网页",
					UserId:    userID,
					Icon:      "material-symbols:web-asset",
					Sort:      1,
					GroupType: "webpage",
				}
				if err := tx.Create(&webPageGroup).Error; err != nil {
					return err
				}

				if err := tx.Model(&models.ItemIcon{}).
					Where("user_id=? AND (item_icon_group_id=0 OR item_icon_group_id IS NULL)", userID).
					Update("item_icon_group_id", websiteGroup.ID).Error; err != nil {
					return err
				}

				groups = append(groups, websiteGroup, webPageGroup)
			} else {
				defaultTitle := "网站"
				defaultIcon := "material-symbols:language"
				if groupType == "webpage" {
					defaultTitle = "网页"
					defaultIcon = "material-symbols:web-asset"
				}
				defaultGroup := models.ItemIconGroup{
					Title:     defaultTitle,
					UserId:    userID,
					Icon:      defaultIcon,
					Sort:      1,
					GroupType: groupType,
				}
				if err := tx.Create(&defaultGroup).Error; err != nil {
					return err
				}
				groups = append(groups, defaultGroup)
			}
		}

		return nil
	})
	if err != nil {
		return nil, err
	}
	return groups, nil
}

func (a *ItemIconGroup) Edit(c *gin.Context) {
	userInfo, _ := base.GetCurrentUserInfo(c)
	req := itemIconGroupEditRequest{}

	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}

	req.Title = strings.TrimSpace(req.Title)
	if req.Title == "" {
		apiReturn.ErrorParamFomat(c, "Title is mandatory")
		return
	}

	rawGroupType := strings.TrimSpace(req.GroupType)

	if req.ID != 0 {
		// 先查原记录确认归属（兼容 MySQL 未改动保存，并保留未显式传入时的原 group_type / is_private）
		var existing models.ItemIconGroup
		if err := global.Db.Where("id=? AND user_id=?", req.ID, userInfo.ID).First(&existing).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				apiReturn.ErrorDataNotFound(c)
				return
			}
			apiReturn.ErrorDatabase(c, err.Error())
			return
		}

		updated := existing
		updated.Icon = req.Icon
		updated.Title = req.Title
		updated.Description = req.Description

		updateMap := map[string]any{
			"icon":        req.Icon,
			"title":       req.Title,
			"description": req.Description,
		}
		if rawGroupType != "" {
			normalizedType := normalizeGroupType(rawGroupType)
			updated.GroupType = normalizedType
			updateMap["group_type"] = normalizedType
		}
		if req.Sort != 0 {
			updated.Sort = req.Sort
			updateMap["sort"] = req.Sort
		}
		if req.IsPrivate != nil {
			updated.IsPrivate = *req.IsPrivate
			updateMap["is_private"] = *req.IsPrivate
		}
		if err := global.Db.Model(&models.ItemIconGroup{}).
			Where("id=? AND user_id=?", req.ID, userInfo.ID).
			Updates(updateMap).Error; err != nil {
			apiReturn.ErrorDatabase(c, err.Error())
			return
		}
		apiReturn.SuccessData(c, updated)
		return
	}

	created := models.ItemIconGroup{
		Icon:        req.Icon,
		Title:       req.Title,
		Description: req.Description,
		Sort:        req.Sort,
		GroupType:   normalizeGroupType(rawGroupType),
		IsPrivate:   req.IsPrivate != nil && *req.IsPrivate,
		UserId:      userInfo.ID,
	}
	if created.Sort == 0 {
		created.Sort = 9999
	}
	if err := global.Db.Create(&created).Error; err != nil {
		apiReturn.ErrorDatabase(c, err.Error())
		return
	}

	apiReturn.SuccessData(c, created)
}

func (a *ItemIconGroup) GetList(c *gin.Context) {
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
	apiReturn.SuccessListData(c, groups, 0)
}

var errAtLeastOneGroup = errors.New("at least one must be retained")

func (a *ItemIconGroup) Deletes(c *gin.Context) {
	req := commonApiStructs.RequestDeleteIds[uint]{}

	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}
	if len(req.Ids) == 0 {
		apiReturn.Success(c)
		return
	}

	seen := make(map[uint]struct{}, len(req.Ids))
	uniqueIds := make([]uint, 0, len(req.Ids))
	for _, id := range req.Ids {
		if id == 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		uniqueIds = append(uniqueIds, id)
	}
	if len(uniqueIds) == 0 {
		apiReturn.Success(c)
		return
	}

	userInfo, _ := base.GetCurrentUserInfo(c)
	unlock := lockGroupInit(userInfo.ID)
	defer unlock()

	txErr := global.Db.Transaction(func(tx *gorm.DB) error {
		var totalCount int64
		if err := tx.Model(&models.ItemIconGroup{}).Where("user_id=?", userInfo.ID).Count(&totalCount).Error; err != nil {
			return err
		}

		var matchCount int64
		if err := tx.Model(&models.ItemIconGroup{}).Where("user_id=? AND id in ?", userInfo.ID, uniqueIds).Count(&matchCount).Error; err != nil {
			return err
		}

		if totalCount-matchCount < 1 {
			return errAtLeastOneGroup
		}

		mitemIcon := models.ItemIcon{}
		if err := tx.Delete(&models.ItemIconGroup{}, "id in ? AND user_id=?", uniqueIds, userInfo.ID).Error; err != nil {
			return err
		}

		if err := mitemIcon.DeleteByItemIconGroupIds(tx, userInfo.ID, uniqueIds); err != nil {
			return err
		}

		return nil
	})

	if errors.Is(txErr, errAtLeastOneGroup) {
		apiReturn.ErrorCode(c, 1201, "At least one must be retained", nil)
		return
	}
	if txErr != nil {
		apiReturn.ErrorDatabase(c, txErr.Error())
		return
	}

	apiReturn.Success(c)
}

// 保存排序
func (a *ItemIconGroup) SaveSort(c *gin.Context) {
	req := commonApiStructs.SortRequest{}

	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}

	if len(req.SortItems) > 500 {
		apiReturn.ErrorParamFomat(c, "Too many sort items (max 500)")
		return
	}

	userInfo, _ := base.GetCurrentUserInfo(c)

	transactionErr := global.Db.Transaction(func(tx *gorm.DB) error {
		for _, v := range req.SortItems {
			if err := tx.Model(&models.ItemIconGroup{}).Where("user_id=? AND id=?", userInfo.ID, v.Id).Update("sort", v.Sort).Error; err != nil {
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
