package models

type File struct {
	BaseModel
	Src      string `json:"src"`
	UserId   uint   `gorm:"index" json:"userId"`
	FileName string `json:"fileName" gorm:"type:varchar(255)"`           // 文件名
	Method   int    `gorm:"type:int(5)" json:"method"`                   // 上传方式
	Ext      string `gorm:"type:varchar(255)" json:"ext"`                // 扩展名
	FileType string `gorm:"type:varchar(32);default:'';index" json:"fileType"` // icon | wallpaper | ''(unknown)
}

// 添加一个文件记录
func (m *File) AddFile(userId uint, fileName, ext, src, fileType string) (File, error) {
	file := File{
		UserId:   userId,
		FileName: fileName,
		Src:      src,
		Ext:      ext,
		FileType: fileType,
	}
	err := Db.Create(&file).Error

	return file, err
}
