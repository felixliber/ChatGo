package dto

type CreateGroupRequest struct {
	Name       string `json:"name" binding:"required"`
	MaxMembers int    `json:"max_members" binding:"required,min=2,max=500"`
}

type JoinGroupRequest struct {
	GroupID int64 `json:"group_id" binding:"required"`
}

type LeaveGroupRequest struct {
	GroupID int64 `json:"group_id" binding:"required"`
}

type GetGroupMessagesRequest struct {
	GroupID int64 `form:"group_id" binding:"required"`
	LastID  int64 `form:"last_id"`
}
