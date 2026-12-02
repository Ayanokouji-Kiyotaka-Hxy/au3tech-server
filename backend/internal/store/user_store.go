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
	ListUsers(ctx context.Context, keyword string, page, size int, sortBy, sortOrder string) ([]model.User, int, error)
	UpdateUser(ctx context.Context, u *model.User) error
	UpdateUserPassword(ctx context.Context, id int, hashedPassword string) error
	DeleteUser(ctx context.Context, id int) (bool, error)
}

// 确保 MySQLStore 实现了 Store 接口
var _ UserStore = (*MySQLStore)(nil)

// userSortableColumns 用户列表可排序字段白名单（前端字段名 -> SQL 排序表达式）
var userSortableColumns = map[string]string{
	"id":        "id",
	"name":      "LOWER(CONVERT(name USING gbk))",
	"email":     "email",
	"role":      "role",
	"createdAt": "created_at",
	"updatedAt": "updated_at",
}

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
func (s *MySQLStore) ListUsers(ctx context.Context, keyword string, page, size int, sortBy, sortOrder string) ([]model.User, int, error) {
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
	orderBy := resolveOrderBy(sortBy, sortOrder, userSortableColumns, "id", "id DESC")
	// 注意：因为 model.User 里的 Password 字段加了 json:"-"，所以即使查出来也不会泄露给前端
	err := db.Order(orderBy).Limit(size).Offset(offset).Find(&users).Error
	if err != nil {
		return nil, 0, err
	}

	return users, int(total), nil
}

// * 更新用户
func (s *MySQLStore) UpdateUser(ctx context.Context, u *model.User) error {
	// 使用 map 局部更新，防止把 password 覆盖成空
	updates := map[string]interface{}{
		"name":  u.Name,
		"email": u.Email,
		"role":  u.Role,
	}

	res := s.gormDB.WithContext(ctx).Model(&model.User{}).Where("id = ?", u.ID).Updates(updates)
	if res.Error != nil {
		var mysqlErr *mysql.MySQLError
		// 1062 是唯一键冲突（比如邮箱已经被别人用了）
		if errors.As(res.Error, &mysqlErr) && mysqlErr.Number == 1062 {
			return ErrDuplicate
		}
		return res.Error
	}

	// 如果影响行数为 0，可能是因为数据没变，也可能是 ID 不存在
	if res.RowsAffected == 0 {
		var count int64
		s.gormDB.WithContext(ctx).Model(&model.User{}).Where("id = ?", u.ID).Count(&count)
		if count == 0 {
			return ErrNotFound
		}
	}
	return nil
}

// * 更新用户密码
func (s *MySQLStore) UpdateUserPassword(ctx context.Context, id int, hashedPassword string) error {
	res := s.gormDB.WithContext(ctx).Model(&model.User{}).Where("id = ?", id).Update("password", hashedPassword)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		var count int64
		s.gormDB.WithContext(ctx).Model(&model.User{}).Where("id = ?", id).Count(&count)
		if count == 0 {
			return ErrNotFound
		}
	}
	return nil
}

// * 删除用户
func (s *MySQLStore) DeleteUser(ctx context.Context, id int) (bool, error) {
	res := s.gormDB.WithContext(ctx).Delete(&model.User{}, id)
	return res.RowsAffected > 0, res.Error
}
