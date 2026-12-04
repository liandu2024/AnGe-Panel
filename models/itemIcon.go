package models

import (
	"sun-panel/models/datatype"

	"gorm.io/gorm"
)

type ItemIcon struct {
	BaseModel
	IconJson        string                    `gorm:"type:text" json:"-"`
	Icon            datatype.ItemIconIconInfo `gorm:"-" json:"icon"`
	Title           string                    `gorm:"type:varchar(200)" json:"title"`
	Url             string                    `gorm:"type:varchar(1000)" json:"url"`
	UrlTitle        string                    `gorm:"type:varchar(100)" json:"urlTitle"`
	LanUrl          string                    `gorm:"type:varchar(1000)" json:"lanUrl"`
	ExtraLinksJson  string                    `gorm:"type:text" json:"-"`
	ExtraLinks      []datatype.ItemExtraLink  `gorm:"-" json:"extraLinks"`
	Description     string                    `gorm:"type:varchar(1000)" json:"description"`
	Note            string                    `gorm:"type:text" json:"note"`
	OpenMethod      int                       `gorm:"type:tinyint(1)" json:"openMethod"`
	Sort            int                       `gorm:"type:int(11)" json:"sort"`
	Pinned          bool                      `gorm:"type:tinyint(1);default:0" json:"pinned"`
	ItemIconGroupId int                       `gorm:"index" json:"itemIconGroupId"`
	UserId          uint                      `gorm:"index" json:"userId"`
	User            User                      `json:"user"`
}

func (m *ItemIcon) DeleteByItemIconGroupIds(db *gorm.DB, userId uint, itemIconGroupIds []uint) (err error) {
	err = db.Delete(&ItemIcon{}, "item_icon_group_id in ? AND user_id=?", itemIconGroupIds, userId).Error
	return
}

func (m *ItemIcon) DeleteByUserId(db *gorm.DB, userId uint) (err error) {
	return db.Delete(&ItemIcon{}, "user_id=?", userId).Error
}
