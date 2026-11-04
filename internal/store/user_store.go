package store

import (
	"context"
	"database/sql"
	"errors"

	"github.com/go-sql-driver/mysql"
	_ "github.com/go-sql-driver/mysql"
)

var ErrNotFound = errors.New("record not found")
var ErrDuplicate = errors.New("record already exists")

// User 是核心的数据模型。
type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

// Store 定义数据存储的接口
type Store interface {
	Create(ctx context.Context, name, email string) (User, error)
	GetByID(ctx context.Context, id int) (User, error)
	Update(ctx context.Context, id int, name, email string) (User, error)
	Delete(ctx context.Context, id int) (bool, error)
	List(ctx context.Context, page, size int) ([]User, int, error)
}

// 确保 MySQLStore 实现了 Store 接口
var _ Store = (*MySQLStore)(nil)

type MySQLStore struct {
	db *sql.DB
}

func NewMySQLStore(dsn string) (*MySQLStore, error) {
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}

	// 连接池基础设置
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)

	// sql.Open 不会立即建立连接，ping 验证连接是否真实可用
	if err := db.Ping(); err != nil {
		return nil, err
	}

	return &MySQLStore{db: db}, nil
}

// Create 新建一个用户并返回
func (s *MySQLStore) Create(ctx context.Context, name, email string) (User, error) {
	result, err := s.db.ExecContext(ctx, "INSERT INTO users (name, email) VALUES (?, ?)", name, email)

	if err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			return User{}, ErrDuplicate
		}
		return User{}, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return User{}, err
	}

	return User{
		ID:    int(id),
		Name:  name,
		Email: email,
	}, nil
}

// GetByID 根据 ID 查找用户
func (s *MySQLStore) GetByID(ctx context.Context, id int) (User, error) {
	var u User
	err := s.db.QueryRowContext(ctx, "SELECT id, name, email FROM users WHERE id = ?", id).Scan(&u.ID, &u.Name, &u.Email)

	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrNotFound
	}
	if err != nil {
		return User{}, err
	}
	return u, nil
}

// Delete 根据 ID 删除用户
func (s *MySQLStore) Delete(ctx context.Context, id int) (bool, error) {
	result, err := s.db.ExecContext(ctx, "DELETE FROM users WHERE id = ?", id)

	if err != nil {
		return false, err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return false, err
	}
	return affected > 0, nil
}

// Update 更新用户信息
func (s *MySQLStore) Update(ctx context.Context, id int, name, email string) (User, error) {
	// 1. 判断用户是否存在
	_, err := s.GetByID(ctx, id)
	if err != nil {
		return User{}, err
	}

	_, err = s.db.ExecContext(ctx, "UPDATE users SET name = ?, email = ? WHERE id = ?", name, email, id)
	if err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			return User{}, ErrDuplicate
		}
		return User{}, err
	}

	return User{
		ID:    id,
		Name:  name,
		Email: email,
	}, nil
}

// List 列表查询
func (s *MySQLStore) List(ctx context.Context, page, size int) ([]User, int, error) {
	// 查询总条数
	var total int
	err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM users").Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * size
	rows, err := s.db.QueryContext(ctx,
		"SELECT id,name, email FROM users ORDER BY id DESC LIMIT ? OFFSET ?",
		size,
		offset,
	)

	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	users := make([]User, 0, size)

	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Name, &u.Email); err != nil {
			return nil, 0, err
		}
		users = append(users, u)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return users, total, nil
}
