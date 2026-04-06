package model

import "time"

// Group 群组
type Group struct {
	ID         int64  `gorm:"primaryKey;autoIncrement"`
	Name       string `gorm:"size:50;not null"`
	OwnerID    int64  `gorm:"not null"`
	MaxMembers int    `gorm:"not null;default:200"`
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// GroupMember 群成员关系
type GroupMember struct {
	ID       int64     `gorm:"primaryKey;autoIncrement"`
	GroupID  int64     `gorm:"not null;uniqueIndex:idx_group_user"`
	UserID   int64     `gorm:"not null;uniqueIndex:idx_group_user"`
	JoinedAt time.Time `gorm:"autoCreateTime"`
}

// GroupMessage 群消息
type GroupMessage struct {
	ID        int64  `gorm:"primaryKey;autoIncrement"`
	GroupID   int64  `gorm:"not null;index"`
	SenderID  int64  `gorm:"not null"`
	Content   string `gorm:"type:text;not null"`
	CreatedAt time.Time
}
