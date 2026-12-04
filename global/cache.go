package global

import (
	"strings"
	"sun-panel/lib/cache"
	"sun-panel/structs"
	"time"
)

// 缓存驱动
const (
	CACHE_DRIVE_REDIS  = "redis"
	CACHE_DRIVE_MEMORY = "memory"
)

// 创建一个缓存区
// | defaultExpiration:默认过期时长
// | cleanupInterval:清理过期的key间隔 0.不清理
// | name:缓存名称
func NewCache[T any](defaultExpiration time.Duration, cleanupInterval time.Duration, name string) cache.Cacher[T] {
	drive := ""
	if Config != nil {
		drive = strings.ToLower(strings.TrimSpace(Config.GetValueString("base", "cache_drive")))
	}
	if drive == "" {
		drive = CACHE_DRIVE_MEMORY
	}
	if Logger != nil {
		Logger.Debugln("缓存驱动:", drive)
	}
	switch drive {
	case CACHE_DRIVE_REDIS:
		if RedisDb != nil {
			redisConfig := structs.IniConfigRedis{}
			if Config != nil {
				if err := Config.GetSection("redis", &redisConfig); err != nil {
					redisConfig.Prefix = ""
				}
			}
			return cache.NewRedisCache[T](RedisDb, redisConfig.Prefix+name, defaultExpiration, cleanupInterval)
		}
		if Logger != nil {
			Logger.Warnf("Redis 未就绪，缓存 %q 自动降级为 memory 驱动", name)
		}
	case CACHE_DRIVE_MEMORY:
	default:
		if Logger != nil {
			Logger.Warnf("不支持的缓存驱动 %q，已回退为 memory 驱动", drive)
		}
	}

	return cache.NewGoCache[T](defaultExpiration, cleanupInterval)
}
