package dao

import (
	"ChatGo/config"
	"ChatGo/model"
)

// CreateMessage 将一条消息写入数据库
func CreateMessage(msg *model.Message) error {
	return config.DB.Create(msg).Error
}

// GetAfter 查询某会话中指定消息ID之后的所有消息
func GetAfter(conversationID, lastAckMsgID int64) ([]model.Message, error) {
	var messages []model.Message
	err := config.DB.Where("conversation_id = ? AND id > ?", conversationID, lastAckMsgID).
		Order("id ASC").
		Find(&messages).Error
	return messages, err
}
