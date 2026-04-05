package dao

import (
	"ChatGo/config"
	"ChatGo/model"
)

// CreateMessage 将一条消息写入数据库
func CreateMessage(msg *model.Message) error {
	return config.DB.Create(msg).Error
}
