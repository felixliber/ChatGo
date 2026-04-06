package router

import (
	"ChatGo/handler"
	"ChatGo/util"
	"net/http"

	"github.com/gin-gonic/gin"
)

func Setup(userHandler *handler.UserHandler, wsHandler *handler.WsHandler, groupHandler *handler.GroupHandler) *gin.Engine {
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

		// 需要JWT鉴权的路由
		authed := v1.Group("/", util.JWTMiddleware())
		{
			group := authed.Group("/group")
			{
				group.POST("/create", groupHandler.CreateGroup)
				group.POST("/join", groupHandler.JoinGroup)
				group.GET("/members", groupHandler.ListMembers)
				group.POST("/leave", groupHandler.LeaveGroup)
				group.GET("/messages", groupHandler.GetGroupMessages)
			}
		}
	}

	return r
}
