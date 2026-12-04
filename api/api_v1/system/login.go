package system

import (
	"crypto/rand"
	"encoding/hex"
	"strings"
	"sun-panel/api/api_v1/common/apiReturn"
	"sun-panel/api/api_v1/common/base"
	"sun-panel/global"
	"sun-panel/lib/cmn"
	"sun-panel/lib/cmn/systemSetting"
	"sun-panel/models"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type LoginApi struct {
}

// 登录输入验证
type LoginLoginVerify struct {
	Username string `json:"username" validate:"required"`
	Password string `json:"password" validate:"required,max=50"`
	VCode    string `json:"vcode" validate:"max=6"`
	Email    string `json:"email"`
}

const (
	loginFailWindow = 15 * time.Minute
	loginMaxFails   = 10
)

type loginAttemptRecord struct {
	fails     int
	windowEnd time.Time
}

var (
	loginAttemptMu  sync.Mutex
	loginAttemptMap = make(map[string]loginAttemptRecord)
)

func loginAttemptKey(ip, username string) string {
	return strings.TrimSpace(ip) + "|" + strings.ToLower(strings.TrimSpace(username))
}

func isLoginRateLimited(key string, now time.Time) bool {
	loginAttemptMu.Lock()
	defer loginAttemptMu.Unlock()
	rec, ok := loginAttemptMap[key]
	if !ok {
		return false
	}
	if now.After(rec.windowEnd) {
		delete(loginAttemptMap, key)
		return false
	}
	return rec.fails >= loginMaxFails
}

func recordLoginFailure(key string, now time.Time) {
	loginAttemptMu.Lock()
	defer loginAttemptMu.Unlock()
	if len(loginAttemptMap) > 4096 {
		for k, v := range loginAttemptMap {
			if now.After(v.windowEnd) {
				delete(loginAttemptMap, k)
			}
		}
	}
	rec, ok := loginAttemptMap[key]
	if !ok || now.After(rec.windowEnd) {
		loginAttemptMap[key] = loginAttemptRecord{fails: 1, windowEnd: now.Add(loginFailWindow)}
		return
	}
	rec.fails++
	loginAttemptMap[key] = rec
}

func clearLoginFailure(key string) {
	loginAttemptMu.Lock()
	defer loginAttemptMu.Unlock()
	delete(loginAttemptMap, key)
}

func generateSessionToken() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err == nil {
		return hex.EncodeToString(b)
	}
	return uuid.NewString() + "-" + cmn.BuildRandCode(16, cmn.RAND_CODE_MODE2)
}

// @Summary 登录账号
// @Accept application/json
// @Produce application/json
// @Param LoginLoginVerify body LoginLoginVerify true "登陆验证信息"
// @Tags user
// @Router /login [post]
func (l LoginApi) Login(c *gin.Context) {
	param := LoginLoginVerify{}
	if err := c.ShouldBindJSON(&param); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}

	if errMsg, err := base.ValidateInputStruct(param); err != nil {
		apiReturn.ErrorParamFomat(c, errMsg)
		return
	}

	settings := systemSetting.ApplicationSetting{}
	global.SystemSetting.GetValueByInterface("system_application", &settings)

	param.Username = strings.TrimSpace(param.Username)
	attemptKey := loginAttemptKey(c.ClientIP(), param.Username)
	now := time.Now()
	if isLoginRateLimited(attemptKey, now) {
		apiReturn.Error(c, "登录失败次数过多，请 15 分钟后再试")
		return
	}

	mUser := models.User{}
	var (
		err  error
		info models.User
	)
	bToken := ""
	if info, err = mUser.GetUserInfoByUsernameAndPassword(param.Username, cmn.PasswordEncryption(param.Password)); err != nil {
		if err == gorm.ErrRecordNotFound {
			recordLoginFailure(attemptKey, now)
			apiReturn.ErrorByCode(c, 1003)
			return
		}
		apiReturn.Error(c, err.Error())
		return
	}

	// 停用或未激活
	if info.Status != 1 {
		apiReturn.ErrorByCode(c, 1004)
		return
	}

	clearLoginFailure(attemptKey)

	bToken = info.Token
	if info.Token == "" {
		for attempts := 0; attempts < 5; attempts++ {
			bToken = cmn.BuildRandCode(32, cmn.RAND_CODE_MODE2)
			if _, err := mUser.GetUserInfoByToken(bToken); err != nil {
				_ = mUser.UpdateUserInfoByUserId(info.ID, map[string]interface{}{
					"token": bToken,
				})
				break
			}
		}
		info.Token = bToken
	}
	info.Password = ""
	info.ReferralCode = ""

	cToken := generateSessionToken()
	global.CUserToken.SetDefault(cToken, bToken)

	c.Set("userInfo", info)
	info.Token = cToken // 采用随机 cToken，隐藏持久化 token
	apiReturn.SuccessData(c, info)
}

// 安全退出
func (l *LoginApi) Logout(c *gin.Context) {
	cToken := c.GetHeader("token")
	if cToken != "" {
		global.CUserToken.Delete(cToken)
	}
	apiReturn.Success(c)
}
