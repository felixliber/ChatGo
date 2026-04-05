package ws

import (
	"sync"

	"github.com/gorilla/websocket"
)

// Hub 管理所有在线用户的 WebSocket 连接
type Hub struct {
	mu    sync.RWMutex
	conns map[int64]*websocket.Conn // userID → 连接
}

// 全局唯一的 Hub 实例
var GlobalHub = &Hub{
	conns: make(map[int64]*websocket.Conn),
}

// Register 用户上线，注册连接
func (h *Hub) Register(userID int64, conn *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.conns[userID] = conn
}

// Unregister 用户下线，移除连接
func (h *Hub) Unregister(userID int64) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.conns, userID)
}

// GetConn 根据 userID 获取连接，不在线返回 nil
func (h *Hub) GetConn(userID int64) *websocket.Conn {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.conns[userID]
}
