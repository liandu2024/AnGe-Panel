package system

import (
	"sun-panel/api/api_v1/common/apiData/systemApiStructs"
	"sun-panel/api/api_v1/common/apiReturn"
	"sun-panel/api/api_v1/middleware"
	"sun-panel/global"
	"sun-panel/models"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

type NoticeApi struct {
}

func (a *NoticeApi) GetListByDisplayType(c *gin.Context) {
	req := systemApiStructs.NoticeGetListByDisplayTypeReq{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}
	if len(req.DisplayType) == 0 {
		apiReturn.SuccessListData(c, []models.Notice{}, 0)
		return
	}

	// 检查是否为有效登录态；未登录访客仅允许查询公开公告，防止泄露仅登录可见的内部公告
	isLoggedIn := false
	if cToken := c.GetHeader("token"); cToken != "" && global.CUserToken != nil {
		if rawVal, ok := global.CUserToken.Get(cToken); ok {
			if bToken, _, valid := middleware.ParseSessionValue(rawVal, time.Now()); valid && bToken != "" {
				isLoggedIn = true
			}
		}
	}

	noticeList := []models.Notice{}
	query := global.Db.Where("display_type in ?", req.DisplayType)
	if !isLoggedIn {
		query = query.Where("is_login != ?", 1)
	}
	if err := query.Find(&noticeList).Error; err != nil {
		apiReturn.ErrorDatabase(c, err.Error())
		return
	}
	apiReturn.SuccessListData(c, noticeList, int64(len(noticeList)))
}
