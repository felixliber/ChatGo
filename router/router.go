package router

import (
	"ChatGo/handler"
	"net/http"

	"github.com/gin-gonic/gin"
)

func Setup(userHandler *handler.UserHandler, wsHandler *handler.WsHandler) *gin.Engine {
	r := gin.Default()

	// 开发阶段：允许跨域
	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	})

	v1 := r.Group("/api/v1")
	{
		v1.POST("/register", userHandler.Register)
		v1.POST("/login", userHandler.Login)
		v1.GET("/ws", wsHandler.Handle)
	}

	return r
}
