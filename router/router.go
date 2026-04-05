package router

import (
	"ChatGo/handler"

	"github.com/gin-gonic/gin"
)

func Setup(userHandler *handler.UserHandler) *gin.Engine {
	r := gin.Default()

	v1 := r.Group("/api/v1")
	{
		v1.POST("/register", userHandler.Register)
		v1.POST("/login", userHandler.Login)
	}

	return r
}
