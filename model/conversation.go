package model

import "time"

// ConversationType 会话类型
type ConversationType int

const (
	ConversationPrivate ConversationType = 1 // 私聊
	ConversationGroup   ConversationType = 2 // 群聊
)

// Conversation 会话表
type Conversation struct {
	ID        int64            `gorm:"primaryKey;autoIncrement" json:"id"`
	Type      ConversationType `gorm:"not null" json:"type"`
	CreatedAt time.Time        `json:"created_at"`
	UpdatedAt time.Time        `json:"updated_at"`
}

// ConversationMember 会话成员表
type ConversationMember struct {
	ConversationID int64     `gorm:"primaryKey" json:"conversation_id"` // 联合主键
	UserID         int64     `gorm:"primaryKey" json:"user_id"`         // 联合主键
	LastAckMsgID   int64     `gorm:"default:0" json:"last_ack_msg_id"`  // 最后确认的消息ID
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}
