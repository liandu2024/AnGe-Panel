package panel

import (
	"encoding/json"
	"errors"
	"strings"
	"sun-panel/api/api_v1/common/apiReturn"
	"sun-panel/api/api_v1/common/base"
	"sun-panel/global"
	"sun-panel/models"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"gorm.io/gorm"
)

type UserConfig struct {
}

// userConfigSetReq 显式限定允许写入的字段，禁止客户端通过 userId 篡改他人配置；
// 使用指针区分“未传该字段”与“显式更新”，避免部分更新把另一字段覆写成 "null"。
type userConfigSetReq struct {
	Panel        *map[string]interface{} `json:"panel"`
	SearchEngine *map[string]interface{} `json:"searchEngine"`
}

func (a *UserConfig) Get(c *gin.Context) {
	userInfo, _ := base.GetCurrentUserInfo(c)
	cfg := models.UserConfig{}
	if err := global.Db.First(&cfg, "user_id=?", userInfo.ID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			apiReturn.ErrorDataNotFound(c)
			return
		}
		apiReturn.ErrorDatabase(c, err.Error())
		return
	}

	if trimmed := strings.TrimSpace(cfg.PanelJson); trimmed != "" && trimmed != "null" {
		if err := json.Unmarshal([]byte(trimmed), &cfg.Panel); err != nil {
			if global.Logger != nil {
				global.Logger.Warnf("UserConfig.Get failed to decode panel_json for user %d: %v", userInfo.ID, err)
			}
			cfg.Panel = nil
		}
	}
	if trimmed := strings.TrimSpace(cfg.SearchEngineJson); trimmed != "" && trimmed != "null" {
		if err := json.Unmarshal([]byte(trimmed), &cfg.SearchEngine); err != nil {
			if global.Logger != nil {
				global.Logger.Warnf("UserConfig.Get failed to decode search_engine_json for user %d: %v", userInfo.ID, err)
			}
			cfg.SearchEngine = nil
		}
	}
	apiReturn.SuccessData(c, cfg)
}

func (a *UserConfig) Set(c *gin.Context) {
	userInfo, _ := base.GetCurrentUserInfo(c)
	req := userConfigSetReq{}

	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}

	var (
		hasPanel        = req.Panel != nil
		hasSearchEngine = req.SearchEngine != nil
		panelJSON       string
		searchJSON      string
	)
	if hasPanel {
		jb, err := json.Marshal(*req.Panel)
		if err != nil {
			apiReturn.ErrorParamFomat(c, "invalid panel config")
			return
		}
		panelJSON = string(jb)
	}
	if hasSearchEngine {
		jb, err := json.Marshal(*req.SearchEngine)
		if err != nil {
			apiReturn.ErrorParamFomat(c, "invalid searchEngine config")
			return
		}
		searchJSON = string(jb)
	}

	if !hasPanel && !hasSearchEngine {
		apiReturn.Success(c)
		return
	}

	err := global.Db.Transaction(func(tx *gorm.DB) error {
		var existing models.UserConfig
		findErr := tx.Where("user_id=?", userInfo.ID).First(&existing).Error
		if errors.Is(findErr, gorm.ErrRecordNotFound) {
			record := models.UserConfig{
				UserId:           userInfo.ID,
				PanelJson:        "{}",
				SearchEngineJson: "{}",
			}
			if hasPanel {
				record.PanelJson = panelJSON
			}
			if hasSearchEngine {
				record.SearchEngineJson = searchJSON
			}
			return tx.Create(&record).Error
		}
		if findErr != nil {
			return findErr
		}

		updates := map[string]interface{}{}
		if hasPanel {
			updates["panel_json"] = panelJSON
		}
		if hasSearchEngine {
			updates["search_engine_json"] = searchJSON
		}
		return tx.Model(&models.UserConfig{}).Where("user_id=?", userInfo.ID).Updates(updates).Error
	})
	if err != nil {
		apiReturn.ErrorDatabase(c, err.Error())
		return
	}

	apiReturn.Success(c)
}
