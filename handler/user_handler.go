package handler

import (
	"ChatGo/dto"
	"ChatGo/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	userService *service.UserService
}

func NewUserHandler(userService *service.UserService) *UserHandler {
	return &UserHandler{userService: userService}
}

// Register 注册接口
func (h *UserHandler) Register(c *gin.Context) {
	var req dto.RegisterReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.Error(1, "参数错误: "+err.Error()))
		return
	}

	userInfo, err := h.userService.Register(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Error(1, err.Error()))
		return
	}

	c.JSON(http.StatusOK, dto.Success(userInfo))
}

// Login 登录接口
func (h *UserHandler) Login(c *gin.Context) {
	var req dto.LoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.Error(1, "参数错误: "+err.Error()))
		return
	}

	resp, err := h.userService.Login(&req)
	if err != nil {
		c.JSON(http.StatusUnauthorized, dto.Error(1, err.Error()))
		return
	}

	c.JSON(http.StatusOK, dto.Success(resp))
}
