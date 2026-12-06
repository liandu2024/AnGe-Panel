package system

import (
	"sun-panel/api/api_v1"
	"sun-panel/api/api_v1/middleware"

	"github.com/gin-gonic/gin"
)

func InitAbout(router *gin.RouterGroup) {
	about := api_v1.ApiGroupApp.ApiSystem.About
	{
		router.POST("about", about.Get)
		router.POST("system/update/check", middleware.LoginInterceptor, about.CheckUpdate)
		router.POST("system/update/apply", middleware.LoginInterceptor, middleware.AdminInterceptor, about.ApplyUpdate)
		router.POST("system/extension/latest", middleware.LoginInterceptor, about.GetExtensionRelease)
	}
}
