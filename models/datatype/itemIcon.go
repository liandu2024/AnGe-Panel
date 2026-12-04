package datatype

import "strings"

const (
	IconScaleLimit   = 20
	MaxItemExtraLink = 20
)

type ItemExtraLink struct {
	Title string `json:"title"`
	Url   string `json:"url"`
}

type ItemIconIconInfo struct {
	ItemType int    `json:"itemType"`
	Src      string `json:"src"`
	Text     string `json:"text"`
	// BgColor  string `json:"bgColor"`
	BackgroundColor string `json:"backgroundColor"`
	Scale           int    `json:"scale,omitempty"`
}

func ClampIconScale(scale int) int {
	if scale > IconScaleLimit {
		return IconScaleLimit
	}
	if scale < -IconScaleLimit {
		return -IconScaleLimit
	}
	return scale
}

func (info *ItemIconIconInfo) Normalize() {
	if info == nil {
		return
	}
	info.Scale = ClampIconScale(info.Scale)
}

// NormalizeForSave 在持久化前规范化图标字段，并清理当前类型不使用的历史残留数据，
// 避免从旧版内联 SVG/Base64 或自定义文本切换图标后仍携带无关大字段。
func (info *ItemIconIconInfo) NormalizeForSave() {
	if info == nil {
		return
	}
	info.Normalize()
	info.Src = strings.TrimSpace(info.Src)
	info.Text = strings.TrimSpace(info.Text)
	info.BackgroundColor = strings.TrimSpace(info.BackgroundColor)
	switch info.ItemType {
	case 1:
		info.Src = ""
	case 2:
		info.Text = ""
	}
}
