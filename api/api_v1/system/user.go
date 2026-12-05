package system

import (
	"fmt"
	"net/url"
	"strings"
	"sun-panel/api/api_v1/common/apiData/systemApiStructs"
	"sun-panel/api/api_v1/common/apiReturn"
	"sun-panel/api/api_v1/common/base"
	"sun-panel/global"
	"sun-panel/lib/cmn"
	"sun-panel/models"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

type UserApi struct{}

var (
	pwdFailMu  sync.Mutex
	pwdFailMap = make(map[uint]loginAttemptRecord)
)

func isValidHeadImageURL(raw string) bool {
	s := strings.TrimSpace(raw)
	if s == "" {
		return true
	}
	if len(s) > 200 {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] <= 0x20 || s[i] == 0x7f {
			return false
		}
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

func (a *UserApi) GetInfo(c *gin.Context) {
	userInfo, _ := base.GetCurrentUserInfo(c)
	apiReturn.SuccessData(c, gin.H{
		"userId":    userInfo.ID,
		"id":        userInfo.ID,
		"headImage": userInfo.HeadImage,
		"name":      userInfo.Name,
		"role":      userInfo.Role,
		// "token":     userInfo.Token,

	})
}

func (a *UserApi) GetAuthInfo(c *gin.Context) {
	userInfo, _ := base.GetCurrentUserInfo(c)
	visitMode := base.GetCurrentVisitMode(c)
	user := models.User{}
	if visitMode == base.VISIT_MODE_PUBLIC {
		// 公开访客模式下隐藏真实账号登录名、ID 与管理员角色，避免账号枚举
		user.HeadImage = userInfo.HeadImage
		user.Name = userInfo.Name
		apiReturn.SuccessData(c, gin.H{
			"user":      user,
			"visitMode": visitMode,
		})
		return
	}
	user.ID = userInfo.ID
	user.HeadImage = userInfo.HeadImage
	user.Name = userInfo.Name
	user.Role = userInfo.Role
	user.Username = userInfo.Username
	apiReturn.SuccessData(c, gin.H{
		"user":      user,
		"visitMode": visitMode,
	})
}

// 修改资料
func (a *UserApi) UpdateInfo(c *gin.Context) {
	userInfo, _ := base.GetCurrentUserInfo(c)
	type UpdateUserInfoStruct struct {
		HeadImage string `json:"headImage"`
		Name      string `json:"name" validate:"max=15,min=3,required"`
	}
	params := UpdateUserInfoStruct{}

	err := c.ShouldBindBodyWith(&params, binding.JSON)
	if err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}

	if errMsg, err := base.ValidateInputStruct(&params); err != nil {
		apiReturn.ErrorParamFomat(c, errMsg)
		return
	}

	params.HeadImage = strings.TrimSpace(params.HeadImage)
	if !isValidHeadImageURL(params.HeadImage) {
		apiReturn.ErrorParamFomat(c, "Invalid headImage URL")
		return
	}

	mUser := models.User{}
	err = mUser.UpdateUserInfoByUserId(userInfo.ID, map[string]interface{}{
		"head_image": params.HeadImage,
		"name":       params.Name,
	})
	// 删除缓存
	global.UserToken.Delete(userInfo.Token)
	if err != nil {
		apiReturn.ErrorDatabase(c, err.Error())
		return
	}
	apiReturn.Success(c)
}

// 修改密码
func (a *UserApi) UpdatePasssword(c *gin.Context) {
	type UpdatePasssStruct struct {
		OldPassword string `json:"oldPassword"`
		NewPassword string `json:"newPassword"`
	}

	params := UpdatePasssStruct{}

	err := c.ShouldBindBodyWith(&params, binding.JSON)
	if err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}
	if utf8.RuneCountInString(params.NewPassword) < 4 || len(params.NewPassword) > 64 {
		apiReturn.ErrorParamFomat(c, "The new password length must be between 4 and 64 characters")
		return
	}
	userInfo, _ := base.GetCurrentUserInfo(c)

	now := time.Now()
	pwdFailMu.Lock()
	if rec, ok := pwdFailMap[userInfo.ID]; ok {
		if now.After(rec.windowEnd) {
			delete(pwdFailMap, userInfo.ID)
		} else if rec.fails >= loginMaxFailsPerIP {
			pwdFailMu.Unlock()
			apiReturn.Error(c, "密码校验失败次数过多，请 15 分钟后再试")
			return
		}
	}
	pwdFailMu.Unlock()

	mUser := models.User{}
	v, err := mUser.GetUserInfoByUid(userInfo.ID)
	if err != nil {
		apiReturn.ErrorParamFomat(c, fmt.Sprintf("user query failed: %v", err))
		return
	}
	if matched, _ := cmn.VerifyPassword(v.Password, params.OldPassword); !matched {
		pwdFailMu.Lock()
		rec, ok := pwdFailMap[userInfo.ID]
		if !ok || now.After(rec.windowEnd) {
			pwdFailMap[userInfo.ID] = loginAttemptRecord{fails: 1, windowEnd: now.Add(loginFailWindow)}
		} else {
			rec.fails++
			pwdFailMap[userInfo.ID] = rec
		}
		pwdFailMu.Unlock()
		// 旧密码不正确
		apiReturn.ErrorByCode(c, 1007)
		return
	}

	pwdFailMu.Lock()
	delete(pwdFailMap, userInfo.ID)
	pwdFailMu.Unlock()

	hashedPwd, hashErr := cmn.HashPassword(params.NewPassword)
	if hashErr != nil {
		apiReturn.ErrorDatabase(c, hashErr.Error())
		return
	}
	res := global.Db.Model(&models.User{}).Where("id", userInfo.ID).Updates(map[string]interface{}{
		"password": hashedPwd,
		"token":    "",
	})
	if res.Error != nil {
		apiReturn.ErrorDatabase(c, res.Error.Error())
		return
	}
	// 删除token缓存（含当前会话 cToken）
	global.UserToken.Delete(userInfo.Token)
	if cToken := c.GetHeader("token"); cToken != "" {
		global.CUserToken.Delete(cToken)
	}
	apiReturn.Success(c)
}

// 获取推荐码
func (a *UserApi) GetReferralCode(c *gin.Context) {
	currentUserInfo, _ := base.GetCurrentUserInfo(c)
	mUser := models.User{}
	userInfo, err := mUser.GetUserInfoByUid(currentUserInfo.ID)
	if err != nil {
		apiReturn.ErrorDatabase(c, err.Error())
		return
	}

	// 为空生成一个
	if userInfo.ReferralCode == "" {
		generated := false
		for attempt := 0; attempt < 20; attempt++ {
			referralCode := cmn.BuildRandCode(8, cmn.RAND_CODE_MODE2)

			// 查询是否有重复的
			var count int64
			if err := global.Db.Model(&models.User{}).Where("referral_code=?", referralCode).Count(&count).Error; err != nil {
				apiReturn.ErrorDatabase(c, err.Error())
				return
			}
			if count != 0 {
				continue
			}

			// 创建新的邀请码
			if err := global.Db.Model(&models.User{}).Where("id=?", userInfo.ID).Update("referral_code", referralCode).Error; err != nil {
				apiReturn.ErrorDatabase(c, err.Error())
				return
			}
			userInfo.ReferralCode = referralCode
			generated = true
			break
		}
		if !generated {
			apiReturn.Error(c, "failed to generate referral code")
			return
		}
	}

	apiReturn.SuccessData(c, systemApiStructs.GetReferralCodeResp{ReferralCode: userInfo.ReferralCode})
}
