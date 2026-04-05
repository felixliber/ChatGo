package dto

import "time"

// WsIncomingMsg 客户端发来的 WebSocket 消息
type WsIncomingMsg struct {
	ToUserID int64  `json:"to_user_id"`
	Content  string `json:"content"`
}

// WsOutgoingMsg 转发给对方的 WebSocket 消息
type WsOutgoingMsg struct {
	FromUserID int64     `json:"from_user_id"`
	ToUserID   int64     `json:"to_user_id"`
	Content    string    `json:"content"`
	CreatedAt  time.Time `json:"created_at"`
}
