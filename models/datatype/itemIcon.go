package datatype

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
