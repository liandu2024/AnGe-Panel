package initialize

import (
	"flag"
	"fmt"
	"log"
	"os"
	"sun-panel/global"
	"sun-panel/initialize/cUserToken"
	"sun-panel/initialize/config"
	"sun-panel/initialize/database"
	"sun-panel/initialize/lang"
	"sun-panel/initialize/other"
	"sun-panel/initialize/redis"
	"sun-panel/initialize/runlog"
	"sun-panel/initialize/systemSettingCache"
	"sun-panel/initialize/userToken"
	"sun-panel/lib/cmn"
	"sun-panel/models"
	"sun-panel/structs"

	"github.com/gin-gonic/gin"
)

var DB_DRIVER = database.SQLITE

func InitApp() error {
	// 1. 先解析命令行与环境变量（支持 -version / -data-dir / -port / -host / -web-dir / -log-file）
	opts, err := ParseRuntimeFlags(flag.CommandLine, os.Args[1:])
	if err != nil {
		return err
	}
	if err := ApplyRuntimeOptions(opts); err != nil {
		return err
	}

	Logo()
	gin.SetMode(global.RUNCODE) // GIN 运行模式

	// 2. 处理独立一次性管理命令（-config / -password-reset），支持搭配 -data-dir
	if opts.GenConfig || opts.ResetPassword {
		runMaintenanceCommand(opts)
	}

	// 3. 日志初始化（已生效 -data-dir 与 -log-file）
	if logger, err := runlog.InitRunlog(global.RUNCODE, "running.log"); err != nil {
		log.Panicln("Log initialization error", err)
		panic(err)
	} else {
		global.Logger = logger
	}

	// 4. 配置初始化
	{
		if cfg, err := config.ConfigInit(); err != nil {
			global.Logger.Errorln("Configuration initialization error", err)
			return err
		} else {
			global.Config = cfg
		}
	}

	// 5. 多语言初始化
	lang.LangInit("zh-cn") // en-us

	// 6. 数据库初始化
	if err := DatabaseConnect(); err != nil {
		global.Logger.Errorln("Database initialization error", err)
		return err
	}

	// 7. Redis 连接
	{
		// 判断是否有使用redis的驱动，没有将不连接
		cacheDrive := global.Config.GetValueString("base", "cache_drive")
		queueDrive := global.Config.GetValueString("base", "queue_drive")
		if cacheDrive == "redis" || queueDrive == "redis" {
			redisConfig := structs.IniConfigRedis{}
			global.Config.GetSection("redis", &redisConfig)
			rdb, err := redis.InitRedis(redis.Options{
				Addr:     redisConfig.Address,
				Password: redisConfig.Password,
				DB:       redisConfig.Db,
			})

			if err != nil {
				log.Panicln("Redis initialization error", err)
				panic(err)
			}
			global.RedisDb = rdb
		}
	}

	// 8. 初始化用户 token 与系统缓存
	global.UserToken = userToken.InitUserToken()
	global.CUserToken = cUserToken.InitCUserToken()
	global.VerifyCodeCachePool = other.InitVerifyCodeCachePool()
	global.SystemSetting = systemSettingCache.InItSystemSettingCache()

	return nil
}

func DatabaseConnect() error {
	// 数据库连接 - 开始
	var dbClientInfo database.DbClient
	databaseDrive := global.Config.GetValueStringOrDefault("base", "database_drive")
	if databaseDrive == database.MYSQL {
		dbClientInfo = &database.MySQLConfig{
			Username:    global.Config.GetValueStringOrDefault("mysql", "username"),
			Password:    global.Config.GetValueStringOrDefault("mysql", "password"),
			Host:        global.Config.GetValueStringOrDefault("mysql", "host"),
			Port:        global.Config.GetValueStringOrDefault("mysql", "port"),
			Database:    global.Config.GetValueStringOrDefault("mysql", "db_name"),
			WaitTimeout: global.Config.GetValueInt("mysql", "wait_timeout"),
		}
	} else {
		dbClientInfo = &database.SQLiteConfig{
			Filename: global.Config.GetValueStringOrDefault("sqlite", "file_path"),
			SeedDir:  global.SeedDir,
		}
	}

	db, err := database.DbInit(dbClientInfo)
	if err != nil {
		log.Println("Database initialization error", err)
		return err
	}
	global.Db = db
	models.Db = global.Db

	if err := database.CreateDatabase(databaseDrive, global.Db); err != nil {
		log.Println("Database migration error", err)
		return err
	}

	// Seed uploads from template if uploads directory is missing
	database.EnsureSeedUploads(global.SeedDir)

	if err := database.NotFoundAndCreateUser(global.Db); err != nil {
		log.Println("Default admin creation error", err)
		return err
	}
	if err := database.NotFoundAndCreateExampleData(global.Db); err != nil {
		log.Println("Example data initialization warning:", err)
	}
	return nil
}

func runMaintenanceCommand(opts RuntimeOptions) {
	if opts.GenConfig {
		fmt.Println("Generating configuration file")
		if err := cmn.AssetsTakeFileToPath("conf.example.ini", "conf/conf.example.ini"); err != nil {
			fmt.Println("ERROR", err.Error())
			os.Exit(1)
		}
		if err := cmn.AssetsTakeFileToPath("conf.example.ini", "conf/conf.ini"); err != nil {
			fmt.Println("ERROR", err.Error())
			os.Exit(1)
		}
		fmt.Println("The configuration file has been created  conf/conf.ini ", "Please modify according to your own needs")
		os.Exit(0)
	}

	if opts.ResetPassword {
		// 初始化仅 stdout 日志，避免 ConfigInit 中 global.Logger 为 nil
		global.LogToFile = false
		if logger, err := runlog.InitRunlog(global.RUNCODE, "running.log"); err == nil {
			global.Logger = logger
		}

		cfg, err := config.ConfigInit()
		if err != nil {
			fmt.Println("ERROR", err.Error())
			os.Exit(1)
		}
		global.Config = cfg

		if err := DatabaseConnect(); err != nil {
			fmt.Println("ERROR", err.Error())
			os.Exit(1)
		}
		defer database.CloseDatabase(global.Db)

		userInfo := models.User{}
		if err := global.Db.Where("role=?", 1).Order("id").First(&userInfo).Error; err != nil {
			fmt.Println("ERROR", err.Error())
			os.Exit(1)
		}

		newPassword := cmn.BuildRandCode(12, cmn.RAND_CODE_MODE1)
		hashedPassword, err := cmn.HashPassword(newPassword)
		if err != nil {
			fmt.Println("ERROR", err.Error())
			os.Exit(1)
		}

		updateInfo := models.User{
			Password: hashedPassword,
			Token:    "",
		}
		if err := global.Db.Select("Password", "Token").Where("id=?", userInfo.ID).Updates(&updateInfo).Error; err != nil {
			fmt.Println("ERROR", err.Error())
			os.Exit(1)
		}

		fmt.Println("The password has been successfully reset. Here is the account information")
		fmt.Println("Username ", userInfo.Username)
		fmt.Println("Password ", newPassword)
		os.Exit(0)
	}
}

func Logo() {
	fmt.Println("     ____            ___                __")
	fmt.Println("    / __/_ _____    / _ \\___ ____  ___ / /")
	fmt.Println("   _\\ \\/ // / _ \\  / ___/ _ `/ _ \\/ -_) / ")
	fmt.Println("  /___/\\_,_/_//_/ /_/   \\_,_/_//_/\\__/_/  ")
	fmt.Println("")

	versionInfo := cmn.GetSysVersionInfo()
	fmt.Println("Version:", versionInfo.Version)
	fmt.Println("Welcome to the AnGe-Panel.")
	fmt.Println("Project address:", "https://github.com/liandu2024/AnGe-Panel")
}
