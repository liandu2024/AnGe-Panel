package openness

import (
	"encoding/json"
	"math"
	"net/url"
	"strconv"
	"strings"
	"sun-panel/api/api_v1/common/apiReturn"
	"sun-panel/global"
	"sun-panel/lib/cmn/systemSetting"
	"sun-panel/models"

	"github.com/gin-gonic/gin"
)

type Openness struct {
}

// LoginAppearance 仅向未登录的登录页暴露纯视觉外观参数，严禁包含任何私密配置或用户数据
type LoginAppearance struct {
	CleanCanvasMode      bool    `json:"cleanCanvasMode"`
	BackgroundImageSrc   string  `json:"backgroundImageSrc"`
	BackgroundBlur       float64 `json:"backgroundBlur"`
	BackgroundMaskNumber float64 `json:"backgroundMaskNumber"`
	BackgroundMaskLight  float64 `json:"backgroundMaskLight"`
	BackgroundMaskDark   float64 `json:"backgroundMaskDark"`
	GlobalRadiusEnabled  bool    `json:"globalRadiusEnabled"`
	GlobalRadiusPx       int     `json:"globalRadiusPx"`
	ControlBgOpacity     int     `json:"controlBgOpacity"`
}

func defaultLoginAppearance() LoginAppearance {
	return LoginAppearance{
		CleanCanvasMode:      false,
		BackgroundImageSrc:   "",
		BackgroundBlur:       20,
		BackgroundMaskNumber: 0.1,
		BackgroundMaskLight:  0.1,
		BackgroundMaskDark:   0.6,
		GlobalRadiusEnabled:  true,
		GlobalRadiusPx:       16,
		ControlBgOpacity:     35,
	}
}

func sanitizeLoginImageSrc(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	// 拒绝控制字符及可能闭合 CSS url(...) 造成样式注入的危险字符
	for i := 0; i < len(s); i++ {
		ch := s[i]
		if ch <= 0x20 || ch == 0x7f || ch == '(' || ch == ')' || ch == '\'' || ch == '"' || ch == '\\' || ch == ';' {
			return ""
		}
	}
	// 允许站内相对路径（拒绝 // 与 /\ 协议相对路径）
	if strings.HasPrefix(s, "/") && !strings.HasPrefix(s, "//") && !strings.HasPrefix(s, "/\\") {
		return s
	}
	u, err := url.Parse(s)
	if err != nil {
		return ""
	}
	scheme := strings.ToLower(u.Scheme)
	if (scheme == "http" || scheme == "https") && u.Host != "" {
		return s
	}
	return ""
}

func toFloat64(v interface{}, fallback float64) float64 {
	switch val := v.(type) {
	case float64:
		if math.IsNaN(val) || math.IsInf(val, 0) {
			return fallback
		}
		return val
	case float32:
		f := float64(val)
		if math.IsNaN(f) || math.IsInf(f, 0) {
			return fallback
		}
		return f
	case int:
		return float64(val)
	case int64:
		return float64(val)
	case json.Number:
		if f, err := val.Float64(); err == nil && !math.IsNaN(f) && !math.IsInf(f, 0) {
			return f
		}
	case string:
		if f, err := strconv.ParseFloat(strings.TrimSpace(val), 64); err == nil && !math.IsNaN(f) && !math.IsInf(f, 0) {
			return f
		}
	}
	return fallback
}

func toBool(v interface{}, fallback bool) bool {
	if b, ok := v.(bool); ok {
		return b
	}
	return fallback
}

func loadLoginAppearance() LoginAppearance {
	appearance := defaultLoginAppearance()
	if global.Db == nil {
		return appearance
	}

	var cfg models.UserConfig
	found := false

	// 仅读取启用状态管理员的面板外观配置，禁止回退读取普通用户配置防止未登录登录页被普通用户污染
	var adminUsers []models.User
	if err := global.Db.Select("id").Where("role = ? AND status = ?", 1, 1).Order("id ASC").Find(&adminUsers).Error; err == nil {
		for _, adminUser := range adminUsers {
			if adminUser.ID == 0 {
				continue
			}
			if err := global.Db.Where("user_id = ?", adminUser.ID).First(&cfg).Error; err == nil && strings.TrimSpace(cfg.PanelJson) != "" {
				found = true
				break
			}
		}
	}
	if !found || strings.TrimSpace(cfg.PanelJson) == "" {
		return appearance
	}

	panelMap := map[string]interface{}{}
	if err := json.Unmarshal([]byte(cfg.PanelJson), &panelMap); err != nil {
		return appearance
	}

	appearance.CleanCanvasMode = toBool(panelMap["cleanCanvasMode"], appearance.CleanCanvasMode)
	if src, ok := panelMap["backgroundImageSrc"].(string); ok {
		appearance.BackgroundImageSrc = sanitizeLoginImageSrc(src)
	}

	blur := toFloat64(panelMap["backgroundBlur"], appearance.BackgroundBlur)
	if blur < 0 {
		blur = 0
	} else if blur > 40 {
		blur = 40
	}
	appearance.BackgroundBlur = blur

	mask := toFloat64(panelMap["backgroundMaskNumber"], appearance.BackgroundMaskNumber)
	if mask < 0 {
		mask = 0
	} else if mask > 0.9 {
		mask = 0.9
	}
	appearance.BackgroundMaskNumber = mask

	maskLight := toFloat64(panelMap["backgroundMaskLight"], appearance.BackgroundMaskLight)
	if maskLight < 0 {
		maskLight = 0
	} else if maskLight > 0.9 {
		maskLight = 0.9
	}
	appearance.BackgroundMaskLight = maskLight

	maskDark := toFloat64(panelMap["backgroundMaskDark"], appearance.BackgroundMaskDark)
	if maskDark < 0 {
		maskDark = 0
	} else if maskDark > 0.9 {
		maskDark = 0.9
	}
	appearance.BackgroundMaskDark = maskDark

	appearance.GlobalRadiusEnabled = toBool(panelMap["globalRadiusEnabled"], appearance.GlobalRadiusEnabled)

	radius := int(math.Round(toFloat64(panelMap["globalRadiusPx"], float64(appearance.GlobalRadiusPx))))
	if radius < 0 {
		radius = 0
	} else if radius > 30 {
		radius = 30
	}
	appearance.GlobalRadiusPx = radius

	opacity := int(math.Round(toFloat64(panelMap["controlBgOpacity"], float64(appearance.ControlBgOpacity))))
	if opacity < 0 {
		opacity = 0
	} else if opacity > 100 {
		opacity = 100
	}
	appearance.ControlBgOpacity = opacity

	return appearance
}

// isPublicVisitEnabled 仅返回是否已开放公开访问空间（布尔标志），绝不暴露公开账号 ID、用户名或私密配置。
func isPublicVisitEnabled() bool {
	if global.SystemSetting == nil || global.Db == nil {
		return false
	}
	var userId *uint
	if err := global.SystemSetting.GetValueByInterface(systemSetting.PANEL_PUBLIC_USER_ID, &userId); err != nil || userId == nil || *userId == 0 {
		return false
	}
	var count int64
	if err := global.Db.Model(&models.User{}).Where("id = ? AND status = ?", *userId, 1).Count(&count).Error; err != nil || count == 0 {
		return false
	}
	return true
}

func (a *Openness) LoginConfig(c *gin.Context) {
	cfg := systemSetting.ApplicationSetting{}
	if global.SystemSetting != nil {
		_ = global.SystemSetting.GetValueByInterface(systemSetting.SYSTEM_APPLICATION, &cfg)
	}
	apiReturn.SuccessData(c, gin.H{
		"loginCaptcha":       cfg.LoginCaptcha,
		"register":           cfg.Register,
		"publicVisitEnabled": isPublicVisitEnabled(),
		"loginAppearance":    loadLoginAppearance(),
	})
}

func (a *Openness) GetDisclaimer(c *gin.Context) {
	if global.SystemSetting == nil {
		apiReturn.SuccessData(c, "")
		return
	}
	content, err := global.SystemSetting.GetValueString(systemSetting.DISCLAIMER)
	if err != nil {
		apiReturn.SuccessData(c, "")
		return
	}
	apiReturn.SuccessData(c, content)
}

func (a *Openness) GetAboutDescription(c *gin.Context) {
	if global.SystemSetting == nil {
		apiReturn.SuccessData(c, "")
		return
	}
	content, err := global.SystemSetting.GetValueString(systemSetting.WEB_ABOUT_DESCRIPTION)
	if err != nil {
		apiReturn.SuccessData(c, "")
		return
	}
	apiReturn.SuccessData(c, content)
}
