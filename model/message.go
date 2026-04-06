package model

import "time"

// Message 私聊消息表
type Message struct {
	ID             int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	ConversationID int64     `gorm:"not null;index" json:"conversation_id"` // 所属会话
	FromUserID     int64     `gorm:"not null;index" json:"from_user_id"`    // 发送者
	Content        string    `gorm:"type:text;not null" json:"content"`     // 消息内容
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}
