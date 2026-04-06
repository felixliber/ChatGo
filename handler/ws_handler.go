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

// WsHandler WebSocket 处理器，持有消息和会话的 DAO
type WsHandler struct {
	msgDAO  *dao.MessageDAO
	convDAO *dao.ConversationDAO
}

// NewWsHandler 构造函数，注入 DAO 依赖
func NewWsHandler(msgDAO *dao.MessageDAO, convDAO *dao.ConversationDAO) *WsHandler {
	return &WsHandler{msgDAO: msgDAO, convDAO: convDAO}
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

// Handle 处理 WebSocket 连接(最耦合的一处，后边看看要不要改)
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

	// 5. 推送离线消息
	h.pushOfflineMessages(userID, conn)

	// 6. 消息读取循环
	for {
		_, data, err := conn.ReadMessage()
		if err != nil {
			log.Printf("用户 %d 断开连接: %v", userID, err)
			break
		}

		var incoming dto.WsIncomingMsg
		if err := json.Unmarshal(data, &incoming); err != nil {
			log.Printf("消息格式错误: %v", err)
			continue
		}

		// 查找或创建私聊会话
		conv, err := h.findOrCreateConversation(userID, incoming.ToUserID)
		if err != nil {
			log.Printf("查找/创建会话失败: %v", err)
			continue
		}

		// 存库
		msg := &model.Message{
			ConversationID: conv.ID,
			FromUserID:     userID,
			Content:        incoming.Content,
		}
		if err := h.msgDAO.CreateMessage(msg); err != nil {
			log.Printf("消息存库失败: %v", err)
			continue
		}

		// 构建转发消息
		outgoing := dto.WsOutgoingMsg{
			FromUserID: userID,
			Content:    incoming.Content,
			CreatedAt:  msg.CreatedAt,
		}

		// 查对方是否在线，在线就转发
		if targetConn := ws.GlobalHub.GetConn(incoming.ToUserID); targetConn != nil {
			if err := targetConn.WriteJSON(outgoing); err != nil {
				log.Printf("转发消息给用户 %d 失败: %v", incoming.ToUserID, err)
			}
			// 对方在线收到了，更新对方的阅读进度
			_ = h.convDAO.UpdateLastAck(conv.ID, incoming.ToUserID, msg.ID)
		}

		// 更新自己的阅读进度
		_ = h.convDAO.UpdateLastAck(conv.ID, userID, msg.ID)
	}
}

// pushOfflineMessages 推送用户的离线消息
func (h *WsHandler) pushOfflineMessages(userID int64, conn *websocket.Conn) {
	members, err := h.convDAO.GetMembersByUser(userID)
	if err != nil {
		log.Printf("查询用户 %d 的会话失败: %v", userID, err)
		return
	}

	for _, m := range members {
		messages, err := h.msgDAO.GetAfter(m.ConversationID, m.LastAckMsgID)
		if err != nil {
			log.Printf("查询会话 %d 离线消息失败: %v", m.ConversationID, err)
			continue
		}
		if len(messages) == 0 {
			continue
		}

		var lastMsgID int64
		for _, msg := range messages {
			outgoing := dto.WsOutgoingMsg{
				FromUserID: msg.FromUserID,
				Content:    msg.Content,
				CreatedAt:  msg.CreatedAt,
			}
			if err := conn.WriteJSON(outgoing); err != nil {
				log.Printf("推送离线消息失败: %v", err)
				return
			}
			lastMsgID = msg.ID
		}

		_ = h.convDAO.UpdateLastAck(m.ConversationID, userID, lastMsgID)
	}
}

// findOrCreateConversation 查找或创建两个用户之间的私聊会话
func (h *WsHandler) findOrCreateConversation(userA, userB int64) (*model.Conversation, error) {
	conv, err := h.convDAO.FindPrivate(userA, userB)
	if err == nil {
		return conv, nil
	}

	newConv := &model.Conversation{Type: model.ConversationPrivate}
	members := []model.ConversationMember{
		{UserID: userA},
		{UserID: userB},
	}
	if err := h.convDAO.CreateWithMembers(newConv, members); err != nil {
		return nil, err
	}
	return newConv, nil
}
