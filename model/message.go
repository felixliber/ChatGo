package model

import "time"

// Message 私聊消息表
type Message struct {
	ID         int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	FromUserID int64     `gorm:"not null;index" json:"from_user_id"` // 发送者
	ToUserID   int64     `gorm:"not null;index" json:"to_user_id"`   // 接收者
	Content    string    `gorm:"type:text;not null" json:"content"`  // 消息内容
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}
