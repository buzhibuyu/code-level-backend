package router

import (
	"github.com/buzhibuyu/code-level-backend/pkg/database"
	"github.com/gin-gonic/gin"
)

func SetupRouter(db *database.Databases) *gin.Engine {
	r := gin.Default()

	return r
}
