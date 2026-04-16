package dao

import (
	"ChatGo/model"

	"gorm.io/gorm"
)

// MessageDAO 消息数据访问对象
type MessageDAO struct {
	db *gorm.DB
}

// NewMessageDAO 构造函数，注入数据库连接
func NewMessageDAO(db *gorm.DB) *MessageDAO {
	return &MessageDAO{db: db}
}

// CreateMessage 将一条消息写入数据库
func (d *MessageDAO) CreateMessage(msg *model.Message) error {
	return d.db.Create(msg).Error
}

// GetAfter 查询某会话中指定消息ID之后的所有消息
func (d *MessageDAO) GetAfter(conversationID, lastAckMsgID int64) ([]model.Message, error) {
	var messages []model.Message
	err := d.db.Where("conversation_id = ? AND id > ?", conversationID, lastAckMsgID).
		Order("id ASC").
		Find(&messages).Error
	return messages, err
}

// BatchCreate 批量写入消息
func (d *MessageDAO) BatchCreate(msgs []model.Message) error {
	return d.db.Create(&msgs).Error
}
