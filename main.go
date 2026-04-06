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
	if err := config.DB.AutoMigrate(&model.User{}, &model.Message{}, &model.Conversation{}, &model.Group{}, &model.GroupMember{}, &model.GroupMessage{}); err != nil {
		log.Fatalf("自动建表失败: %v", err)
	}

	// 组装各层
	userDAO := dao.NewUserDAO(config.DB)
	msgDAO := dao.NewMessageDAO(config.DB)
	convDAO := dao.NewConversationDAO(config.DB)
	groupDAO := dao.NewGroupDAO(config.DB) // 新增

	userService := service.NewUserService(userDAO)
	groupService := service.NewGroupService(groupDAO) // 新增

	userHandler := handler.NewUserHandler(userService)
	wsHandler := handler.NewWsHandler(msgDAO, convDAO)
	groupHandler := handler.NewGroupHandler(groupService) // 新增

	// 启动服务
	r := router.Setup(userHandler, wsHandler, groupHandler) // 新增参数

	port := viper.GetInt("server.port")
	log.Printf("服务启动在 :%d", port)
	if err := r.Run(fmt.Sprintf(":%d", port)); err != nil {
		log.Fatalf("启动失败: %v", err)
	}
}
