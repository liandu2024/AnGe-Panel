package global

import (
	"io/fs"
	"sun-panel/initialize/database"
	"sun-panel/lib/cache"
	"sun-panel/lib/cmn/systemSetting"
	"sun-panel/lib/iniConfig"
	"sun-panel/lib/language"
	"sun-panel/models"

	redis "github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

var (
	ISDOCKER    = ""      // 是否为docker模式运行
	RUNCODE     = "debug" // 运行模式：debug | release
	BUILDCOMMIT = ""      // 可选构建 commit 信息
	// DB_MYSQL  = "mysql"
	// DB_SQLITE = "sqlite"
	DB_DRIVER = database.SQLITE

	// 运行时目录与自定义监听配置（支持 Linux systemd / OpenWrt procd 单二进制运行）
	EmbeddedWebFS fs.FS
	WebDir        string
	SeedDir       string
	DataDir       string
	ListenHost    string
	ListenPort    string
	LogToFile     = true
)

// var Log *cmn.LogStruct

var (
	Lang *language.LangStructObj

	UserToken           cache.Cacher[models.User]
	CUserToken          cache.Cacher[string] // 用户token
	Logger              *zap.SugaredLogger
	LoggerLevel         = zap.NewAtomicLevel() // 支持通过http以及配置文件动态修改日志级别
	VerifyCodeCachePool cache.Cacher[string]
	Config              *iniConfig.IniConfig
	Db                  *gorm.DB
	RedisDb             *redis.Client
	SystemSetting       *systemSetting.SystemSettingCache
	RateLimit           *RateLimiter
)
