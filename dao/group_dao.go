package dao

import "gorm.io/gorm"
import "ChatGo/model"

type GroupDAO struct {
	db *gorm.DB
}

func NewGroupDAO(db *gorm.DB) *GroupDAO {
	return &GroupDAO{db: db}
}

// CreateGroup 创建群
func (d *GroupDAO) CreateGroup(group *model.Group) error {
	return d.db.Create(group).Error
}

// FindGroupByID 查询群信息
func (d *GroupDAO) FindGroupByID(groupID int64) (*model.Group, error) {
	var group model.Group
	err := d.db.First(&group, groupID).Error
	return &group, err
}

// AddMember 加入群（检查重复由唯一索引保证）
func (d *GroupDAO) AddMember(member *model.GroupMember) error {
	return d.db.Create(member).Error
}

// IsMember 判断用户是否在群内
func (d *GroupDAO) IsMember(groupID, userID int64) (bool, error) {
	var count int64
	err := d.db.Model(&model.GroupMember{}).
		Where("group_id = ? AND user_id = ?", groupID, userID).
		Count(&count).Error
	return count > 0, err
}

// MemberCount 当前群人数
func (d *GroupDAO) MemberCount(groupID int64) (int64, error) {
	var count int64
	err := d.db.Model(&model.GroupMember{}).
		Where("group_id = ?", groupID).
		Count(&count).Error
	return count, err
}

// ListMembers 获取群成员列表
func (d *GroupDAO) ListMembers(groupID int64) ([]model.GroupMember, error) {
	var members []model.GroupMember
	err := d.db.Where("group_id = ?", groupID).Find(&members).Error
	return members, err
}

// RemoveMember 退出群
func (d *GroupDAO) RemoveMember(groupID, userID int64) error {
	return d.db.Where("group_id = ? AND user_id = ?", groupID, userID).
		Delete(&model.GroupMember{}).Error
}

// SaveGroupMessage 保存群消息
func (d *GroupDAO) SaveGroupMessage(msg *model.GroupMessage) error {
	return d.db.Create(msg).Error
}

// ListGroupMessages 拉取群历史消息（离线用）
func (d *GroupDAO) ListGroupMessages(groupID int64, lastID int64) ([]model.GroupMessage, error) {
	var msgs []model.GroupMessage
	err := d.db.Where("group_id = ? AND id > ?", groupID, lastID).
		Order("id ASC").
		Find(&msgs).Error
	return msgs, err
}
