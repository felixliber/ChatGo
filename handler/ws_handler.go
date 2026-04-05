package handler

import (
	"ChatGo/dao"
	"ChatGo/dto"
	"ChatGo/model"
	"ChatGo/util"
	"ChatGo/ws"
	"encoding/json"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

type WsHandler struct{}

// WebSocket 升级器
var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // 开发阶段允许所有来源
	},
}

// Handle 处理 WebSocket 连接
func (h *WsHandler) Handle(c *gin.Context) {
	// 1. 从 URL query 参数中取 token
	token := c.Query("token")
	if token == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "缺少 token"})
		return
	}

	// 2. 验证 JWT，解析出 userID
	userID, err := util.ParseToken(token)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "token 无效"})
		return
	}

	// 3. 升级为 WebSocket 连接
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("WebSocket 升级失败: %v", err)
		return
	}
	defer conn.Close()

	// 4. 注册到 Hub
	ws.GlobalHub.Register(userID, conn)
	defer ws.GlobalHub.Unregister(userID)
	log.Printf("用户 %d 已上线", userID)

	// 5. 消息读取循环
	for {
		_, data, err := conn.ReadMessage()
		if err != nil {
			log.Printf("用户 %d 断开连接: %v", userID, err)
			break
		}

		// 解析客户端发来的消息
		var incoming dto.WsIncomingMsg
		if err := json.Unmarshal(data, &incoming); err != nil {
			log.Printf("消息格式错误: %v", err)
			continue
		}

		// 存库
		msg := &model.Message{
			FromUserID: userID,
			ToUserID:   incoming.ToUserID,
			Content:    incoming.Content,
		}
		if err := dao.CreateMessage(msg); err != nil {
			log.Printf("消息存库失败: %v", err)
			continue
		}

		// 构建转发消息
		outgoing := dto.WsOutgoingMsg{
			FromUserID: userID,
			ToUserID:   incoming.ToUserID,
			Content:    incoming.Content,
			CreatedAt:  msg.CreatedAt,
		}

		// 查对方是否在线，在线就转发
		if targetConn := ws.GlobalHub.GetConn(incoming.ToUserID); targetConn != nil {
			if err := targetConn.WriteJSON(outgoing); err != nil {
				log.Printf("转发消息给用户 %d 失败: %v", incoming.ToUserID, err)
			}
		}
	}
}
