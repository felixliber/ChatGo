package handler

import (
	"ChatGo/dto"
	"ChatGo/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type GroupHandler struct {
	groupService *service.GroupService
}

func NewGroupHandler(groupService *service.GroupService) *GroupHandler {
	return &GroupHandler{groupService: groupService}
}

// CreateGroup POST /api/v1/group/create
func (h *GroupHandler) CreateGroup(c *gin.Context) {
	userID := c.GetInt64("user_id")
	var req dto.CreateGroupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.Error(400, err.Error()))
		return
	}
	group, err := h.groupService.CreateGroup(userID, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.Error(500, err.Error()))
		return
	}
	c.JSON(http.StatusOK, dto.Success(group))
}

// JoinGroup POST /api/v1/group/join
func (h *GroupHandler) JoinGroup(c *gin.Context) {
	userID := c.GetInt64("user_id")
	var req dto.JoinGroupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.Error(400, err.Error()))
		return
	}
	if err := h.groupService.JoinGroup(req.GroupID, userID); err != nil {
		c.JSON(http.StatusBadRequest, dto.Error(400, err.Error()))
		return
	}
	c.JSON(http.StatusOK, dto.Success(nil))
}

// ListMembers GET /api/v1/group/members?group_id=1
func (h *GroupHandler) ListMembers(c *gin.Context) {
	groupID, err := strconv.ParseInt(c.Query("group_id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Error(400, err.Error()))
		return
	}
	members, err := h.groupService.ListMembers(groupID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.Error(500, err.Error()))
		return
	}
	c.JSON(http.StatusOK, dto.Success(members))
}

// LeaveGroup POST /api/v1/group/leave
func (h *GroupHandler) LeaveGroup(c *gin.Context) {
	userID := c.GetInt64("user_id")
	var req dto.LeaveGroupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.Error(400, err.Error()))
		return
	}
	if err := h.groupService.LeaveGroup(req.GroupID, userID); err != nil {
		c.JSON(http.StatusBadRequest, dto.Error(400, err.Error()))
		return
	}
	c.JSON(http.StatusOK, dto.Success(nil))
}

// GetGroupMessages GET /api/v1/group/messages?group_id=1&last_id=0
func (h *GroupHandler) GetGroupMessages(c *gin.Context) {
	userID := c.GetInt64("user_id")
	var req dto.GetGroupMessagesRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.Error(400, err.Error()))
		return
	}
	msgs, err := h.groupService.GetGroupMessages(req.GroupID, userID, req.LastID)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Error(400, err.Error()))
		return
	}
	c.JSON(http.StatusOK, dto.Success(msgs))
}
