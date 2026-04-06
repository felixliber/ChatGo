package main

import (
	"ChatGo/config"
	"ChatGo/dao"
	"ChatGo/handler"
	"ChatGo/model"
	"ChatGo/router"
	"ChatGo/service"
	"fmt"
	"log"

	"github.com/spf13/viper"
)

func main() {
	// 初始化配置和数据库
	config.Init()

	// 自动建表
	if err := config.DB.AutoMigrate(&model.User{}, &model.Message{}, &model.Conversation{}, &model.ConversationMember{}); err != nil {
		log.Fatalf("自动建表失败: %v", err)
	}

	// 组装各层
	userDAO := dao.NewUserDAO(config.DB)
	userService := service.NewUserService(userDAO)
	userHandler := handler.NewUserHandler(userService)
	wsHandler := &handler.WsHandler{}

	// 启动服务
	r := router.Setup(userHandler, wsHandler)

	port := viper.GetInt("server.port")
	log.Printf("服务启动在 :%d", port)
	if err := r.Run(fmt.Sprintf(":%d", port)); err != nil {
		log.Fatalf("启动失败: %v", err)
	}
}
