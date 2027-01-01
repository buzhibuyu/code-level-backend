package main

import (
	"fmt"
	"log"

	"github.com/buzhibuyu/code-level-backend/config"
	"github.com/buzhibuyu/code-level-backend/pkg/database"
	"github.com/buzhibuyu/code-level-backend/router"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}
	db, err := database.InitMySQL(cfg.Databases.MySQL)
	if err != nil {
		log.Fatalf("MySQL 初始化失败: %v", err)
	}
	log.Println("MySQL 连接成功")
	if err := database.Migrate(db); err != nil {
		log.Fatalf("数据库迁移失败: %v", err)
	}

	log.Println("数据库迁移成功")
	dbs := &database.Databases{
		MySQL: db,
	}
	gin.SetMode(cfg.Server.Mode)
	r := router.SetupRouter(dbs)

	if err := r.Run(fmt.Sprintf(":%d", cfg.Server.Port)); err != nil {
		log.Fatalf("服务器启动失败: %v", err)
	}

}
