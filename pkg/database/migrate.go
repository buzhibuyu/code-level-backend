package database

import (
	"github.com/buzhibuyu/code-level-backend/internal/model"
	"gorm.io/gorm"
)

//Migrate 负责数据库表结构迁移
func Migrate(db *gorm.DB)error{
	err:= db.AutoMigrate(&model.User{})
	if err!= nil{
		return err
	}
	return nil
}