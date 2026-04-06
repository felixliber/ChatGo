package dao

import (
	"ChatGo/model"

	"gorm.io/gorm"
)

// ConversationDAO 会话数据访问对象
type ConversationDAO struct {
	db *gorm.DB
}

// NewConversationDAO 构造函数，注入数据库连接
func NewConversationDAO(db *gorm.DB) *ConversationDAO {
	return &ConversationDAO{db: db}
}

// FindPrivate 查找两个用户之间的私聊会话
func (d *ConversationDAO) FindPrivate(userA, userB int64) (*model.Conversation, error) {
	var conv model.Conversation
	err := d.db.Where("type = ? AND id IN (?)",
		model.ConversationPrivate,
		d.db.Table("conversation_members").
			Select("conversation_id").
			Where("user_id IN ?", []int64{userA, userB}).
			Group("conversation_id").
			Having("COUNT(*) = 2 AND COUNT(DISTINCT user_id) = 2"),
	).First(&conv).Error

	if err != nil {
		return nil, err
	}
	return &conv, nil
}

// CreateWithMembers 在事务中创建会话和成员记录
func (d *ConversationDAO) CreateWithMembers(conv *model.Conversation, members []model.ConversationMember) error {
	return d.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(conv).Error; err != nil {
			return err
		}
		for i := range members {
			members[i].ConversationID = conv.ID
		}
		return tx.Create(&members).Error
	})
}

// GetMembersByUser 查询该用户所有的会话成员记录
func (d *ConversationDAO) GetMembersByUser(userID int64) ([]model.ConversationMember, error) {
	var members []model.ConversationMember
	err := d.db.Where("user_id = ?", userID).Find(&members).Error
	return members, err
}

// UpdateLastAck 更新用户在某会话中的阅读进度
func (d *ConversationDAO) UpdateLastAck(conversationID, userID, msgID int64) error {
	return d.db.Model(&model.ConversationMember{}).
		Where("conversation_id = ? AND user_id = ?", conversationID, userID).
		Update("last_ack_msg_id", msgID).Error
}

// GetOtherMember 查找会话中除自己以外的成员
func (d *ConversationDAO) GetOtherMember(conversationID, userID int64) (*model.ConversationMember, error) {
	var member model.ConversationMember
	err := d.db.Where("conversation_id = ? AND user_id != ?", conversationID, userID).
		First(&member).Error
	if err != nil {
		return nil, err
	}
	return &member, nil
}
