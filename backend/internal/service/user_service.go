package service

import (
	"context"
	"errors"
	"goserver/internal/model"
	"goserver/internal/store"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	store store.UserStore
}

func NewUserService(s store.UserStore) *UserService {
	return &UserService{store: s}
}

func (s *UserService) Register(ctx context.Context, req *model.RegisterRequest) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	user := &model.User{
		Name:     req.Name,
		Email:    req.Email,
		Password: string(hash),
		Role:     "user",
	}

	return s.store.CreateUser(ctx, user)
}

func (s *UserService) Login(ctx context.Context, req *model.LoginRequest) (string, error) {
	user, err := s.store.GetUserByEmail(ctx, req.Email)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return "", errors.New("invalid email or password")
		}
		return "", err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return "", errors.New("invalid email or password")
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"userId": user.ID,
		"role":   user.Role,
		"exp":    time.Now().Add(24 * time.Hour).Unix(),
	})

	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "my-super-secret-key"
	}

	return token.SignedString([]byte(secret))
}

func (s *UserService) GetUserByID(ctx context.Context, id int) (*model.User, error) {
	return s.store.GetUserByID(ctx, id)
}

// * 更新用户自己的密码
func (s *UserService) ChangeOwnPassword(ctx context.Context, userID int, req *model.ChangePasswordPayload) error {
	if req.NewPassword == "" {
		return errors.New("new password is required")
	}
	if len(req.NewPassword) < 6 {
		return errors.New("new password must be at least 6 characters")
	}
	if req.OldPassword == req.NewPassword {
		return errors.New("new password must be different from old passwprd")
	}

	// 查出当前用户 (拿到旧的密码哈希)
	user, err := s.store.GetUserByID(ctx, userID)
	if err != nil {
		return err
	}

	// 校验旧密码是否正确
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.OldPassword)); err != nil {
		return errors.New("old password is incorrect")
	}

	// 对新密码进行哈希加密
	hash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	// 更新密码 (复用我们之前写好的 UpdateUserPassword 方法)
	return s.store.UpdateUserPassword(ctx, userID, string(hash))
}

// * 获取用户列表
func (s *UserService) ListUsers(ctx context.Context, keyword string, page, size int, sortBy, sortOrder string) ([]model.User, int, error) {
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 10
	}
	return s.store.ListUsers(ctx, keyword, page, size, sortBy, sortOrder)
}

// * 创建用户
func (s *UserService) CreateUser(ctx context.Context, req *model.CreateUserPayload) (*model.User, error) {
	if req.Password == "" {
		return nil, errors.New("password is required")
	}

	// 密码哈希加密
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	role := req.Role
	if role == "" {
		role = "user" // 默认角色
	}

	user := &model.User{
		Name:     req.Name,
		Email:    req.Email,
		Password: string(hash),
		Role:     role,
	}

	if err := s.store.CreateUser(ctx, user); err != nil {
		return nil, err
	}
	return user, nil
}

// * 更新用户
func (s *UserService) UpdateUser(ctx context.Context, id int, req *model.UpdateUserPayload) (*model.User, error) {
	user := &model.User{
		ID:    id,
		Name:  req.Name,
		Email: req.Email,
		Role:  req.Role,
	}

	if err := s.store.UpdateUser(ctx, user); err != nil {
		return nil, err
	}
	return user, nil
}

// * 更新用户密码
func (s *UserService) ResetPassword(ctx context.Context, id int, req *model.ResetPasswordPayload) error {
	if req.Password == "" {
		return errors.New("new password is required")
	}

	// 对新密码进行加密
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	return s.store.UpdateUserPassword(ctx, id, string(hash))
}

// * 删除用户
func (s *UserService) DeleteUser(ctx context.Context, id int) error {
	ok, err := s.store.DeleteUser(ctx, id)
	if err != nil {
		return err
	}
	if !ok {
		return store.ErrNotFound
	}
	return nil
}
