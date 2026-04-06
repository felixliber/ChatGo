package dao

import (
	"ChatGo/config"
	"ChatGo/model"

	"gorm.io/gorm"
)

// FindPrivate 查找两个用户之间的私聊会话
func FindPrivate(userA, userB int64) (*model.Conversation, error) {
	var conv model.Conversation
	// 子查询：找到同时包含两个用户的私聊会话
	err := config.DB.Where("type = ? AND id IN (?)",
		model.ConversationPrivate,
		config.DB.Table("conversation_members").
			Select("conversation_id").
			Where("user_id IN ?", []int64{userA, userB}).
			Group("conversation_id").
			Having("COUNT(DISTINCT user_id) = 2"),
	).First(&conv).Error

	if err != nil {
		return nil, err
	}
	return &conv, nil
}

// CreateWithMembers 在事务中创建会话和成员记录
func CreateWithMembers(conv *model.Conversation, members []model.ConversationMember) error {
	return config.DB.Transaction(func(tx *gorm.DB) error {
		// 先创建会话
		if err := tx.Create(conv).Error; err != nil {
			return err
		}
		// 给成员设置会话ID
		for i := range members {
			members[i].ConversationID = conv.ID
		}
		// 批量创建成员
		return tx.Create(&members).Error
	})
}

// GetMembersByUser 查询该用户所有的会话成员记录
func GetMembersByUser(userID int64) ([]model.ConversationMember, error) {
	var members []model.ConversationMember
	err := config.DB.Where("user_id = ?", userID).Find(&members).Error
	return members, err
}

// UpdateLastAck 更新用户在某会话中的阅读进度
func UpdateLastAck(conversationID, userID, msgID int64) error {
	return config.DB.Model(&model.ConversationMember{}).
		Where("conversation_id = ? AND user_id = ?", conversationID, userID).
		Update("last_ack_msg_id", msgID).Error
}

// GetOtherMember 查找会话中除自己以外的成员
func GetOtherMember(conversationID, userID int64) (*model.ConversationMember, error) {
	var member model.ConversationMember
	err := config.DB.Where("conversation_id = ? AND user_id != ?", conversationID, userID).
		First(&member).Error
	if err != nil {
		return nil, err
	}
	return &member, nil
}
