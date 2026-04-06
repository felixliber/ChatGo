package service

import (
	"ChatGo/dao"
	"ChatGo/dto"
	"ChatGo/model"
	"errors"
	"time"
)

type GroupService struct {
	groupDAO *dao.GroupDAO
}

func NewGroupService(groupDAO *dao.GroupDAO) *GroupService {
	return &GroupService{groupDAO: groupDAO}
}

// CreateGroup 创建群，创建者自动成为群主和第一个成员
func (s *GroupService) CreateGroup(ownerID int64, req dto.CreateGroupRequest) (*model.Group, error) {
	group := &model.Group{
		Name:       req.Name,
		OwnerID:    ownerID,
		MaxMembers: req.MaxMembers,
	}
	if err := s.groupDAO.CreateGroup(group); err != nil {
		return nil, err
	}
	// 群主自动入群
	member := &model.GroupMember{
		GroupID:  group.ID,
		UserID:   ownerID,
		JoinedAt: time.Now(),
	}
	if err := s.groupDAO.AddMember(member); err != nil {
		return nil, err
	}
	return group, nil
}

// JoinGroup 加入群
func (s *GroupService) JoinGroup(groupID, userID int64) error {
	group, err := s.groupDAO.FindGroupByID(groupID)
	if err != nil {
		return errors.New("群不存在")
	}
	// 检查是否已在群内
	already, err := s.groupDAO.IsMember(groupID, userID)
	if err != nil {
		return err
	}
	if already {
		return errors.New("已在群内")
	}
	// 检查是否超出人数上限
	count, err := s.groupDAO.MemberCount(groupID)
	if err != nil {
		return err
	}
	if count >= int64(group.MaxMembers) {
		return errors.New("群已满")
	}
	member := &model.GroupMember{
		GroupID:  groupID,
		UserID:   userID,
		JoinedAt: time.Now(),
	}
	return s.groupDAO.AddMember(member)
}

// ListMembers 获取群成员列表
func (s *GroupService) ListMembers(groupID int64) ([]model.GroupMember, error) {
	return s.groupDAO.ListMembers(groupID)
}

// LeaveGroup 退出群（群主不能退）
func (s *GroupService) LeaveGroup(groupID, userID int64) error {
	group, err := s.groupDAO.FindGroupByID(groupID)
	if err != nil {
		return errors.New("群不存在")
	}
	if group.OwnerID == userID {
		return errors.New("群主不能退群")
	}
	return s.groupDAO.RemoveMember(groupID, userID)
}

// GetGroupMessages 拉取群历史消息
func (s *GroupService) GetGroupMessages(groupID, userID, lastID int64) ([]model.GroupMessage, error) {
	// 确认用户在群内
	ok, err := s.groupDAO.IsMember(groupID, userID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errors.New("不在群内")
	}
	return s.groupDAO.ListGroupMessages(groupID, lastID)
}
