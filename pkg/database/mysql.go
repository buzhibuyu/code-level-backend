package database

import (
	"fmt"

	"github.com/buzhibuyu/code-level-backend/config"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func InitMySQL(cfg config.MySQLConfig) (*gorm.DB, error) {
	// 1. 拼接 DSN
	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.Username, cfg.Password,
		cfg.Host,
		cfg.Port,
		cfg.Database,
	)
	// 2. 调用 gorm.Open()
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	// 3. 获取底层 sql.DB
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	// 4. 设置连接池
	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)

	// 5. 检查数据库连接
	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("mysql连接失败: %w", err)
	}

	// 6. 返回数据库连接
	return db, nil

}
