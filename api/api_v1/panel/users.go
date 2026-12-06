package panel

import (
	"errors"
	"strings"
	"sun-panel/api/api_v1/common/apiReturn"
	"sun-panel/api/api_v1/common/base"
	"sun-panel/global"
	"sun-panel/lib/cmn"
	"sun-panel/lib/cmn/systemSetting"
	"sun-panel/models"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"gorm.io/gorm"
)

// 此API 临时使用，后期带有管理功能，将废除！！！
type UsersApi struct {
}

var (
	ErrUsersApiAtLeastKeepOne = errors.New("at least keep one")
)

func (a UsersApi) Create(c *gin.Context) {
	param := models.User{}
	if err := c.ShouldBindBodyWith(&param, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}

	if errMsg, err := base.ValidateInputStruct(param); err != nil {
		apiReturn.ErrorParamFomat(c, errMsg)
		return
	}

	param.Username = strings.TrimSpace(param.Username)
	if utf8.RuneCountInString(param.Username) < 4 {
		apiReturn.ErrorParamFomat(c, "The account must be no less than 4 characters long")
		return
	}
	if utf8.RuneCountInString(param.Password) < 4 || len(param.Password) > 64 {
		apiReturn.ErrorParamFomat(c, "Password length must be between 4 and 64 characters")
		return
	}
	if param.Role != 1 && param.Role != 2 {
		param.Role = 2
	}

	hashedPwd, err := cmn.HashPassword(param.Password)
	if err != nil {
		apiReturn.ErrorDatabase(c, err.Error())
		return
	}

	mUser := models.User{
		Username:  strings.TrimSpace(param.Username),
		Password:  hashedPwd,
		Name:      param.Name,
		HeadImage: strings.TrimSpace(param.HeadImage),
		Status:    1,
		Role:      param.Role,
	}

	errUsernameExists := errors.New("username exists")
	txErr := global.Db.Transaction(func(tx *gorm.DB) error {
		var activeCount int64
		if err := tx.Model(&models.User{}).Where("username = ?", mUser.Username).Count(&activeCount).Error; err != nil {
			return err
		}
		if activeCount > 0 {
			return errUsernameExists
		}
		// 清理历史软删除残留的同名记录，避免触发 user.username 唯一约束冲突
		if err := tx.Unscoped().Where("username = ? AND deleted_at IS NOT NULL", mUser.Username).Delete(&models.User{}).Error; err != nil {
			return err
		}
		return tx.Create(&mUser).Error
	})
	if errors.Is(txErr, errUsernameExists) {
		apiReturn.Error(c, "该账号已存在")
		return
	}
	if txErr != nil {
		apiReturn.ErrorDatabase(c, txErr.Error())
		return
	}

	apiReturn.SuccessData(c, gin.H{"userId": mUser.ID})
}

func (a UsersApi) Deletes(c *gin.Context) {
	type UserIds struct {
		UserIds []uint
	}
	param := UserIds{}
	if err := c.ShouldBindBodyWith(&param, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		c.Abort()
		return
	}
	if len(param.UserIds) == 0 {
		apiReturn.Success(c)
		return
	}

	var deletedTokens []string
	txErr := global.Db.Transaction(func(tx *gorm.DB) error {
		mitemIconGroup := models.ItemIconGroup{}

		var victims []models.User
		if err := tx.Select("id, token").Where("id in ?", param.UserIds).Find(&victims).Error; err != nil {
			return err
		}
		for _, victim := range victims {
			if victim.Token != "" {
				deletedTokens = append(deletedTokens, victim.Token)
			}
		}

		for _, v := range param.UserIds {
			// 删除图标
			if err := tx.Delete(&models.ItemIcon{}, "user_id=?", v).Error; err != nil {
				return err
			}
			// 删除分组
			if err := mitemIconGroup.DeleteByUserId(tx, v); err != nil {
				return err
			}
			// 删除模块配置
			if err := tx.Delete(&models.ModuleConfig{}, "user_id=?", v).Error; err != nil {
				return err
			}
			// 删除用户配置
			if err := tx.Delete(&models.UserConfig{}, "user_id=?", v).Error; err != nil {
				return err
			}
			// 删除上传文件记录
			if err := tx.Delete(&models.File{}, "user_id=?", v).Error; err != nil {
				return err
			}
		}

		if err := tx.Unscoped().Where("id in ?", param.UserIds).Delete(&models.User{}).Error; err != nil {
			return err
		}

		// 验证是否还存在启用状态的管理员
		var count int64
		if err := tx.Model(&models.User{}).Where("role = ? AND status = ?", 1, 1).Count(&count).Error; err != nil {
			return err
		} else if count == 0 {
			return ErrUsersApiAtLeastKeepOne
		}

		return nil
	})
	if txErr == ErrUsersApiAtLeastKeepOne {
		apiReturn.ErrorByCode(c, 1201)
		return
	} else if txErr != nil {
		apiReturn.ErrorDatabase(c, txErr.Error())
		return
	}
	for _, tok := range deletedTokens {
		global.UserToken.Delete(tok)
	}

	apiReturn.Success(c)
}

func (a UsersApi) Update(c *gin.Context) {
	param := models.User{}
	if err := c.ShouldBindBodyWith(&param, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		c.Abort()
		return
	}

	if param.Password == "" {
		param.Password = "-" // 修改不允许修改密码，为了验证通过
	}

	// param.Mail = param.Username // 密码邮箱同时修改
	if errMsg, err := base.ValidateInputStruct(param); err != nil {
		apiReturn.ErrorParamFomat(c, errMsg)
		return
	}

	param.Username = strings.TrimSpace(param.Username)
	if utf8.RuneCountInString(param.Username) < 4 {
		// 账号不得少于4个字符
		apiReturn.ErrorParamFomat(c, "The account must be no less than 4 characters long")
		return
	}
	if param.Role != 1 && param.Role != 2 {
		apiReturn.ErrorParamFomat(c, "Invalid role")
		return
	}

	allowField := []string{"Username", "Name", "Mail", "Token", "Role"}

	// 密码不为默认“-”空，修改密码
	if param.Password != "-" {
		if utf8.RuneCountInString(param.Password) < 4 || len(param.Password) > 64 {
			apiReturn.ErrorParamFomat(c, "Password length must be between 4 and 64 characters")
			return
		}
		hashedPwd, hashErr := cmn.HashPassword(param.Password)
		if hashErr != nil {
			apiReturn.ErrorDatabase(c, hashErr.Error())
			return
		}
		param.Password = hashedPwd
		allowField = append(allowField, "Password")
	}

	var oldUser models.User
	errUserNotFound := errors.New("user not found")
	errUsernameExists := errors.New("username exists")

	txErr := global.Db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("id = ?", param.ID).First(&oldUser).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errUserNotFound
			}
			return err
		}

		var conflictCount int64
		if err := tx.Model(&models.User{}).Where("username = ? AND id != ?", param.Username, param.ID).Count(&conflictCount).Error; err != nil {
			return err
		}
		if conflictCount > 0 {
			return errUsernameExists
		}

		// 清理历史软删除残留的同名记录，避免改名时触发 user.username 唯一约束冲突
		if err := tx.Unscoped().Where("username = ? AND deleted_at IS NOT NULL AND id != ?", param.Username, param.ID).Delete(&models.User{}).Error; err != nil {
			return err
		}

		// 事务内校验，防止并发降级导致系统失去全部启用状态管理员
		if oldUser.Role == 1 && param.Role != 1 {
			var otherAdminCount int64
			if err := tx.Model(&models.User{}).Where("role = 1 AND status = 1 AND id != ?", param.ID).Count(&otherAdminCount).Error; err != nil {
				return err
			}
			if otherAdminCount == 0 {
				return ErrUsersApiAtLeastKeepOne
			}
		}

		param.Token = "" // 修改资料就重置token
		return tx.Select(allowField).Where("id=?", param.ID).Updates(&param).Error
	})
	if errors.Is(txErr, errUserNotFound) {
		apiReturn.ErrorDataNotFound(c)
		return
	}
	if errors.Is(txErr, errUsernameExists) {
		apiReturn.Error(c, "该账号已存在")
		return
	}
	if errors.Is(txErr, ErrUsersApiAtLeastKeepOne) {
		apiReturn.Error(c, "At least one administrator must be retained")
		return
	}
	if txErr != nil {
		apiReturn.ErrorDatabase(c, txErr.Error())
		return
	}
	if oldUser.Token != "" {
		global.UserToken.Delete(oldUser.Token)
	}
	param.Password = ""
	param.Token = ""
	apiReturn.SuccessData(c, param)
}

func (a UsersApi) GetList(c *gin.Context) {

	type ParamsStruct struct {
		models.User
		Limit   int    `json:"limit"`
		Page    int    `json:"page"`
		Keyword string `json:"keyword"`
	}

	param := ParamsStruct{}
	if err := c.ShouldBindBodyWith(&param, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		c.Abort()
		return
	}

	if param.Page < 1 {
		param.Page = 1
	}
	if param.Limit <= 0 {
		param.Limit = 10
	} else if param.Limit > 200 {
		param.Limit = 200
	}

	var (
		list  []models.User
		count int64
	)
	db := global.Db.Model(&models.User{})

	// 查询条件
	if kw := strings.TrimSpace(param.Keyword); kw != "" {
		db = db.Where("name LIKE ? OR username LIKE ?", "%"+kw+"%", "%"+kw+"%")
	}

	if err := db.Count(&count).Error; err != nil {
		apiReturn.ErrorDatabase(c, err.Error())
		return
	}
	if err := db.Omit("Password", "Token").Limit(param.Limit).Offset((param.Page - 1) * param.Limit).Find(&list).Error; err != nil {
		apiReturn.ErrorDatabase(c, err.Error())
		return
	}

	apiReturn.SuccessListData(c, list, count)
}

func (a UsersApi) SetPublicVisitUser(c *gin.Context) {
	type Req struct {
		UserId *uint `json:"userId"`
	}

	req := Req{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}

	if req.UserId != nil {
		userInfo := models.User{}
		if err := global.Db.First(&userInfo, "id=?", req.UserId).Error; err != nil {
			apiReturn.ErrorDataNotFound(c)
			return
		}
	}

	if err := global.SystemSetting.Set(systemSetting.PANEL_PUBLIC_USER_ID, req.UserId); err != nil {
		apiReturn.Error(c, "set fail")
		return
	}
	apiReturn.Success(c)
}

func (a UsersApi) GetPublicVisitUser(c *gin.Context) {
	var userId *uint
	if err := global.SystemSetting.GetValueByInterface(systemSetting.PANEL_PUBLIC_USER_ID, &userId); err == nil && userId != nil {
		userInfo := models.User{}
		if err := global.Db.Omit("Password", "Token").First(&userInfo, "id=?", userId).Error; err == nil {
			userInfo.Password = ""
			userInfo.Token = ""
			apiReturn.SuccessData(c, userInfo)
			return
		}
	}

	// 没有此配置
	apiReturn.ErrorDataNotFound(c)
}
