package middleware

import (
	"strconv"
	"strings"
	"sun-panel/api/api_v1/common/apiReturn"
	"sun-panel/global"
	"sun-panel/models"
	"time"

	"github.com/gin-gonic/gin"
)

const sessionMaxLifetime = 7 * 24 * time.Hour

// EncodeSessionValue 将持久化 bToken 与签发时间戳编码为会话缓存值，用于限制单次登录的绝对最长有效期（7 天）。
func EncodeSessionValue(bToken string, issuedAt time.Time) string {
	return "v2|" + strconv.FormatInt(issuedAt.Unix(), 10) + "|" + bToken
}

// ParseSessionValue 解码会话缓存值；兼容旧版纯 bToken（未带签发时间），若超过绝对有效期则判定已过期。
func ParseSessionValue(raw string, now time.Time) (bToken string, rawToKeep string, valid bool) {
	if raw == "" {
		return "", "", false
	}
	if strings.HasPrefix(raw, "v2|") {
		parts := strings.SplitN(raw, "|", 3)
		if len(parts) != 3 || parts[2] == "" {
			return "", "", false
		}
		ts, err := strconv.ParseInt(parts[1], 10, 64)
		if err != nil || ts <= 0 {
			return "", "", false
		}
		if now.Sub(time.Unix(ts, 0)) > sessionMaxLifetime {
			return "", "", false
		}
		return parts[2], raw, true
	}
	return raw, raw, true
}

func LoginInterceptor(c *gin.Context) {
	// 获得token
	cToken := c.GetHeader("token")

	// 没有token信息视为未登录
	if cToken == "" {
		apiReturn.ErrorByCode(c, 1000)
		c.Abort()
		return
	}

	rawVal, ok := global.CUserToken.Get(cToken)
	token, keepVal, valid := ParseSessionValue(rawVal, time.Now())
	if !ok || !valid || token == "" {
		if ok && !valid {
			global.CUserToken.Delete(cToken)
		}
		apiReturn.ErrorByCode(c, 1001)
		c.Abort()
		return
	}

	// 直接返回缓存的用户信息
	if userInfo, success := global.UserToken.Get(token); success {
		if userInfo.Status != 1 {
			global.UserToken.Delete(token)
			global.CUserToken.Delete(cToken)
			apiReturn.ErrorByCode(c, 1004)
			c.Abort()
			return
		}
		c.Set("userInfo", userInfo)
		return
	}

	mUser := models.User{}
	// 去库中查询是否存在该用户；否则返回错误
	if info, err := mUser.GetUserInfoByToken(token); err != nil || info.Token == "" || info.ID == 0 {
		apiReturn.ErrorCode(c, 1001, global.Lang.Get("login.err_token_expire"), nil)
		c.Abort()
		return
	} else if info.Status != 1 {
		global.CUserToken.Delete(cToken)
		apiReturn.ErrorByCode(c, 1004)
		c.Abort()
		return
	} else {
		// 通过 设置当前用户信息（保留原始签发时间，禁止超过 7 天无限滑动续期）
		info.Password = ""
		global.UserToken.SetDefault(info.Token, info)
		global.CUserToken.SetDefault(cToken, keepVal)
		c.Set("userInfo", info)
	}
}

// 不验证缓存直接验证库省去没有缓存每次都要手动登录的问题
func LoginInterceptorDev(c *gin.Context) {
	token := c.GetHeader("token")
	mUser := models.User{}
	if info, err := mUser.GetUserInfoByToken(token); err != nil || info.ID == 0 {
		apiReturn.ErrorCode(c, 1001, global.Lang.Get("login.err_token_expire"), nil)
		c.Abort()
		return
	} else {
		c.Set("userInfo", info)
	}
}
