package main

import (
	"github.com/gin-gonic/gin"
)

func main() {
	roter := gin.Default()

	roter.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})

	})

	roter.Run(":8080")

}
