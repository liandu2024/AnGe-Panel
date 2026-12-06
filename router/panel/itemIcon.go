package panel

import (
	"sun-panel/api/api_v1"
	"sun-panel/api/api_v1/middleware"

	"github.com/gin-gonic/gin"
)

func InitItemIcon(router *gin.RouterGroup) {
	itemIcon := api_v1.ApiGroupApp.ApiPanel.ItemIcon
	igoutuIcon := &api_v1.ApiGroupApp.ApiPanel.IgoutuIcon
	iconifyIcon := &api_v1.ApiGroupApp.ApiPanel.IconifyIcon
	siteIcon := &api_v1.ApiGroupApp.ApiPanel.SiteIcon

	r := router.Group("", middleware.LoginInterceptor)
	{
		r.POST("/panel/itemIcon/edit", itemIcon.Edit)
		r.POST("/panel/itemIcon/deletes", itemIcon.Deletes)
		r.POST("/panel/itemIcon/saveSort", itemIcon.SaveSort)
		r.POST("/panel/itemIcon/saveSortBatch", itemIcon.SaveSortBatch)
		r.POST("/panel/itemIcon/addMultiple", itemIcon.AddMultiple)
		r.POST("/panel/itemIcon/importAppend", itemIcon.ImportAppend)
		r.POST("/panel/itemIcon/importOverwrite", itemIcon.ImportOverwrite)
		r.POST("/panel/backup/export", itemIcon.ExportBackupZip)
		r.POST("/panel/backup/import", itemIcon.ImportBackupZip)
		r.POST("/panel/itemIcon/getSiteFavicon", itemIcon.GetSiteFavicon)

		// 目标站点图标多源探测与离线落盘
		r.POST("/panel/icon/site/candidates", siteIcon.Candidates)
		r.POST("/panel/icon/site/download", siteIcon.Download)

		// igoutu.cn 在线图标搜索与下载落盘
		r.GET("/panel/icon/igoutu/search", igoutuIcon.Search)
		r.POST("/panel/icon/igoutu/download", igoutuIcon.Download)

		// icon-sets.iconify.design 在线图标搜索与下载落盘
		r.GET("/panel/icon/iconify/search", iconifyIcon.Search)
		r.POST("/panel/icon/iconify/download", iconifyIcon.Download)
	}

	// 在线图标预览代理（仅接受白名单正则标识并锁定上游/服务端缓存，供 <img> 直接加载）
	router.GET("/panel/icon/site/preview/:id", siteIcon.Preview)
	router.GET("/panel/icon/igoutu/preview/:id", igoutuIcon.Preview)
	router.GET("/panel/icon/iconify/preview/:prefix/:name", iconifyIcon.Preview)

	// 公开模式
	rPublic := router.Group("", middleware.PublicModeInterceptor)
	{
		rPublic.POST("/panel/itemIcon/getListByGroupId", itemIcon.GetListByGroupId)
		rPublic.POST("/panel/itemIcon/getListWithGroups", itemIcon.GetListWithGroups)
	}
}
