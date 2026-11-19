package store

import (
	"context"
	"database/sql"
	"errors"
	"goserver/internal/model"

	"github.com/go-sql-driver/mysql"
	_ "github.com/go-sql-driver/mysql"
	"gorm.io/gorm"
)

// UserStore 定义数据存储的接口
type UserStore interface {
	CreateUser(ctx context.Context, u *model.User) error
	GetUserByID(ctx context.Context, id int) (*model.User, error)
	GetUserByEmail(ctx context.Context, email string) (*model.User, error)
	ListUsers(ctx context.Context, keyword string, page, size int) ([]model.User, int, error)
}

// 确保 MySQLStore 实现了 Store 接口
var _ UserStore = (*MySQLStore)(nil)

// * 创建用户
func (s *MySQLStore) CreateUser(ctx context.Context, u *model.User) error {
	res, err := s.db.ExecContext(
		ctx,
		"INSERT INTO users (name, email, password, role) VALUES (?, ?, ?, ?)",
		u.Name, u.Email, u.Password, u.Role,
	)

	if err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			return ErrDuplicate
		}
		return err
	}

	id, _ := res.LastInsertId()
	u.ID = int(id)

	return nil
}

// * ID 查找用户
func (s *MySQLStore) GetUserByID(ctx context.Context, id int) (*model.User, error) {
	var u model.User
	err := s.gormDB.WithContext(ctx).First(&u, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

// * Email查找用户
func (s *MySQLStore) GetUserByEmail(ctx context.Context, email string) (*model.User, error) {
	var u model.User
	err := s.db.QueryRowContext(
		ctx,
		"SELECT id, name, email, password, role, created_at, updated_at FROM users WHERE email = ?",
		email,
	).Scan(&u.ID, &u.Name, &u.Email, &u.Password, &u.Role, &u.CreatedAt, &u.UpdatedAt)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

// * 获取用户列表
func (s *MySQLStore) ListUsers(ctx context.Context, keyword string, page, size int) ([]model.User, int, error) {
	db := s.gormDB.WithContext(ctx).Model(&model.User{})

	// 模糊搜索：匹配姓名或邮箱
	if keyword != "" {
		db = db.Where("name LIKE ? OR email LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}

	// 查总数
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 查分页数据
	var users []model.User
	offset := (page - 1) * size
	// 注意：因为 model.User 里的 Password 字段加了 json:"-"，所以即使查出来也不会泄露给前端
	err := db.Order("id DESC").Limit(size).Offset(offset).Find(&users).Error
	if err != nil {
		return nil, 0, err
	}

	return users, int(total), nil
}
