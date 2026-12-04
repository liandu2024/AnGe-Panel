package cUserToken

import (
	"sun-panel/global"
	"sun-panel/lib/cache"
)

// InitCUserToken 初始化客户端会话缓存：不设自动过期上限（仅在主动退出登录、改密或账号停用时失效）。
func InitCUserToken() cache.Cacher[string] {
	return global.NewCache[string](-1, 0, "CUserToken")
}
