package dto

import "time"

// WsIncomingMsg 客户端发来的 WebSocket 消息
type WsIncomingMsg struct {
	ToUserID int64  `json:"to_user_id"`
	Content  string `json:"content"`
	SentAt   int64  `json:"sent_at"` // 发送方时间戳，毫秒
}

// WsOutgoingMsg 转发给对方的 WebSocket 消息
type WsOutgoingMsg struct {
	FromUserID int64     `json:"from_user_id"`
	Content    string    `json:"content"`
	CreatedAt  time.Time `json:"created_at"`
	SentAt     int64     `json:"sent_at"` // 原样透传，用于计算延迟
}
