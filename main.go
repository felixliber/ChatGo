package main

import (
	"ChatGo/config"
	"ChatGo/dao"
	"ChatGo/handler"
	"ChatGo/model"
	"ChatGo/router"
	"ChatGo/service"
	"ChatGo/util"
	"ChatGo/worker"
	"fmt"
	"log"

	"github.com/spf13/viper"
)

func main() {
	// 初始化配置和数据库
	config.Init()
	util.InitSnowflake()

	// 自动建表
	if err := config.DB.AutoMigrate(&model.User{}, &model.Message{}, &model.Conversation{}, &model.Group{}, &model.GroupMember{}, &model.GroupMessage{}); err != nil {
		log.Fatalf("自动建表失败: %v", err)
	}

	// 组装各层
	userDAO := dao.NewUserDAO(config.DB)
	msgDAO := dao.NewMessageDAO(config.DB)
	convDAO := dao.NewConversationDAO(config.DB)
	groupDAO := dao.NewGroupDAO(config.DB)
	redisDAO := dao.NewRedisDAO(config.RDB)

	userService := service.NewUserService(userDAO)
	groupService := service.NewGroupService(groupDAO)

	userHandler := handler.NewUserHandler(userService)
	wsHandler := handler.NewWsHandler(msgDAO, convDAO, redisDAO)
	groupHandler := handler.NewGroupHandler(groupService)

	// 启动Worker
	w := worker.NewMessageWorker(redisDAO, msgDAO)
	go w.Start()

	// 启动服务
	r := router.Setup(userHandler, wsHandler, groupHandler)

	port := viper.GetInt("server.port")
	log.Printf("服务启动在 :%d", port)
	if err := r.Run(fmt.Sprintf(":%d", port)); err != nil {
		log.Fatalf("启动失败: %v", err)
	}
}
