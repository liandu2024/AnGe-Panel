package system

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strings"
	"sun-panel/api/api_v1/common/apiReturn"
	"sun-panel/api/api_v1/common/base"
	"sun-panel/api/api_v1/middleware"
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

// 登录输入验证（与用户创建/改密统一为最多 64 字符）
type LoginLoginVerify struct {
	Username       string `json:"username" validate:"required"`
	Password       string `json:"password" validate:"required,max=64"`
	VCode          string `json:"vcode" validate:"max=6"`
	VerificationId string `json:"verificationId" validate:"max=64"`
	Email          string `json:"email"`
}

const (
	loginFailWindow       = 15 * time.Minute
	loginMaxFailsPerIP    = 10
	loginMaxFailsPerUser  = 20
	loginAttemptMapMaxCap = 4096
)

type loginAttemptRecord struct {
	fails     int
	windowEnd time.Time
}

var (
	loginAttemptMu      sync.Mutex
	loginAttemptMap     = make(map[string]loginAttemptRecord)
	loginUserAttemptMap = make(map[string]loginAttemptRecord)
)

func loginAttemptKey(ip, username string) string {
	return strings.TrimSpace(ip) + "|" + strings.ToLower(strings.TrimSpace(username))
}

func loginUserKey(username string) string {
	return strings.ToLower(strings.TrimSpace(username))
}

func isRecordRateLimited(m map[string]loginAttemptRecord, key string, limit int, now time.Time) bool {
	rec, ok := m[key]
	if !ok {
		return false
	}
	if now.After(rec.windowEnd) {
		delete(m, key)
		return false
	}
	return rec.fails >= limit
}

func recordAttemptLocked(m map[string]loginAttemptRecord, key string, now time.Time) {
	if len(m) > loginAttemptMapMaxCap {
		for k, v := range m {
			if now.After(v.windowEnd) {
				delete(m, k)
			}
		}
		if len(m) > loginAttemptMapMaxCap {
			toDrop := len(m) - loginAttemptMapMaxCap/2
			for k := range m {
				delete(m, k)
				toDrop--
				if toDrop <= 0 {
					break
				}
			}
		}
	}
	rec, ok := m[key]
	if !ok || now.After(rec.windowEnd) {
		m[key] = loginAttemptRecord{fails: 1, windowEnd: now.Add(loginFailWindow)}
		return
	}
	rec.fails++
	m[key] = rec
}

func isLoginRateLimited(ipKey, userKey string, now time.Time) bool {
	loginAttemptMu.Lock()
	defer loginAttemptMu.Unlock()
	return isRecordRateLimited(loginAttemptMap, ipKey, loginMaxFailsPerIP, now) ||
		isRecordRateLimited(loginUserAttemptMap, userKey, loginMaxFailsPerUser, now)
}

func recordLoginFailure(ipKey, userKey string, now time.Time) {
	loginAttemptMu.Lock()
	defer loginAttemptMu.Unlock()
	recordAttemptLocked(loginAttemptMap, ipKey, now)
	recordAttemptLocked(loginUserAttemptMap, userKey, now)
}

func clearLoginFailure(ipKey, userKey string) {
	loginAttemptMu.Lock()
	defer loginAttemptMu.Unlock()
	delete(loginAttemptMap, ipKey)
	delete(loginUserAttemptMap, userKey)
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
	if global.SystemSetting != nil {
		_ = global.SystemSetting.GetValueByInterface(systemSetting.SYSTEM_APPLICATION, &settings)
	}

	// 若系统开启登录验证码，则强制在后端校验一次性图形验证码
	if settings.LoginCaptcha {
		errCode, verId := base.VerificationCheck(strings.TrimSpace(param.VerificationId), strings.TrimSpace(param.VCode))
		if errCode == apiReturn.ERROR_CODE_VERIFICATION_MUST {
			apiReturn.ErrorCode(c, errCode, "verification required", gin.H{"verificationId": verId})
			return
		}
		if errCode != apiReturn.ERROR_CODE_SUCCESS {
			apiReturn.ErrorCode(c, errCode, "verification failed", nil)
			return
		}
	}

	param.Username = strings.TrimSpace(param.Username)
	ipKey := loginAttemptKey(c.ClientIP(), param.Username)
	uKey := loginUserKey(param.Username)
	now := time.Now()
	if isLoginRateLimited(ipKey, uKey, now) {
		apiReturn.Error(c, "登录失败次数过多，请 15 分钟后再试")
		return
	}

	mUser := models.User{}
	info, err := mUser.GetUserInfoByUsername(param.Username)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			recordLoginFailure(ipKey, uKey, now)
			apiReturn.ErrorByCode(c, 1003)
			return
		}
		if global.Logger != nil {
			global.Logger.Errorf("Login query user error: %v", err)
		}
		apiReturn.Error(c, "登录失败，请稍后重试")
		return
	}

	matched, needsUpgrade := cmn.VerifyPassword(info.Password, param.Password)
	if !matched {
		recordLoginFailure(ipKey, uKey, now)
		apiReturn.ErrorByCode(c, 1003)
		return
	}

	// 停用或未激活
	if info.Status != 1 {
		apiReturn.ErrorByCode(c, 1004)
		return
	}

	clearLoginFailure(ipKey, uKey)

	// 兼容存量 MD5 账号：校验通过后在后端平滑重哈希升级为加盐 bcrypt
	if needsUpgrade {
		if newHash, hashErr := cmn.HashPassword(param.Password); hashErr == nil {
			if upErr := global.Db.Model(&models.User{}).Where("id = ?", info.ID).Update("password", newHash).Error; upErr != nil && global.Logger != nil {
				global.Logger.Warnf("Login bcrypt upgrade failed for user %d: %v", info.ID, upErr)
			}
		}
	}

	bToken := info.Token
	if bToken == "" {
		persisted := false
		for attempts := 0; attempts < 5; attempts++ {
			candidate := cmn.BuildRandCode(32, cmn.RAND_CODE_MODE2)
			_, findErr := mUser.GetUserInfoByToken(candidate)
			if findErr != nil && !errors.Is(findErr, gorm.ErrRecordNotFound) {
				if global.Logger != nil {
					global.Logger.Errorf("Login check token uniqueness failed: %v", findErr)
				}
				apiReturn.Error(c, "登录失败，请稍后重试")
				return
			}
			if findErr == nil {
				continue
			}
			// 原子条件更新：仅当数据库 token 仍为空时写入，防止并发首次登录互相覆盖
			res := global.Db.Model(&models.User{}).Where("id = ? AND (token = '' OR token IS NULL)", info.ID).Update("token", candidate)
			if res.Error != nil {
				if global.Logger != nil {
					global.Logger.Errorf("Login persist token failed for user %d: %v", info.ID, res.Error)
				}
				apiReturn.Error(c, "登录失败，请稍后重试")
				return
			}
			if res.RowsAffected > 0 {
				bToken = candidate
				persisted = true
				break
			}
			// 已被并发登录写入 token，重新读取数据库中的正式 token
			if refreshed, refErr := mUser.GetUserInfoByUid(info.ID); refErr == nil && refreshed.Token != "" {
				bToken = refreshed.Token
				persisted = true
				break
			}
		}
		if !persisted || bToken == "" {
			apiReturn.Error(c, "登录失败，请稍后重试")
			return
		}
		info.Token = bToken
	}

	info.Password = ""
	info.ReferralCode = ""

	cToken := generateSessionToken()
	global.CUserToken.SetDefault(cToken, middleware.EncodeSessionValue(bToken, now))

	c.Set("userInfo", info)
	info.Token = cToken // 采用随机 cToken，隐藏持久化 token
	apiReturn.SuccessData(c, info)
}

// 安全退出
func (l *LoginApi) Logout(c *gin.Context) {
	cToken := c.GetHeader("token")
	if cToken != "" && global.CUserToken != nil {
		global.CUserToken.Delete(cToken)
	}
	apiReturn.Success(c)
}
