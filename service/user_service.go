package service

import (
	"ChatGo/dao"
	"ChatGo/dto"
	"ChatGo/model"
	"ChatGo/util"
	"errors"
)

type UserService struct {
	userDAO *dao.UserDAO
}

func NewUserService(userDAO *dao.UserDAO) *UserService {
	return &UserService{userDAO: userDAO}
}

// Register 注册：查重 -> 哈希密码 -> 创建用户
func (s *UserService) Register(req *dto.RegisterReq) (*dto.UserInfo, error) {
	// 检查用户名是否已存在
	existing, err := s.userDAO.FindByUsername(req.Username)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, errors.New("用户名已存在")
	}

	// 哈希密码
	hash, err := util.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	// 创建用户
	user := &model.User{
		Username:     req.Username,
		PasswordHash: hash,
		Nickname:     req.Nickname,
	}
	if err := s.userDAO.Create(user); err != nil {
		return nil, err
	}

	return &dto.UserInfo{
		ID:       user.ID,
		Username: user.Username,
		Nickname: user.Nickname,
		Avatar:   user.Avatar,
	}, nil
}

// Login 登录：查用户 -> 校验密码 -> 签发 token
func (s *UserService) Login(req *dto.LoginReq) (*dto.LoginResp, error) {
	// 查找用户
	user, err := s.userDAO.FindByUsername(req.Username)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errors.New("用户名或密码错误")
	}

	// 校验密码
	if !util.CheckPassword(req.Password, user.PasswordHash) {
		return nil, errors.New("用户名或密码错误")
	}

	// 签发 token
	token, err := util.GenerateToken(user.ID)
	if err != nil {
		return nil, err
	}

	return &dto.LoginResp{
		Token: token,
		User: dto.UserInfo{
			ID:       user.ID,
			Username: user.Username,
			Nickname: user.Nickname,
			Avatar:   user.Avatar,
		},
	}, nil
}
