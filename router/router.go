package router

import (
	"github.com/buzhibuyu/code-level-backend/internal/handler"
	"github.com/buzhibuyu/code-level-backend/internal/repository"
	"github.com/buzhibuyu/code-level-backend/internal/service"
	"github.com/buzhibuyu/code-level-backend/pkg/database"
	"github.com/gin-gonic/gin"
)

func SetupRouter(db *database.Databases) *gin.Engine {
	r := gin.Default()
// 组装依赖
	userRepo := repository.NewUserRepository(db.MySQL) // 注意：看你 database 包里面，是不是 DB *gorm.DB
	authSvc := service.NewAuthService(userRepo)
	authHdl := handler.NewAuthHandler(authSvc)

	// 路由分组
	authGroup := r.Group("/api/auth")
	{
		authGroup.POST("/register", authHdl.Register)
		// authGroup.POST("/login", authHdl.Login)
	}
	return r
}
