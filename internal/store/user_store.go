package store

import (
	"context"
	"database/sql"
	"errors"
	"goserver/internal/model"

	"github.com/go-sql-driver/mysql"
	_ "github.com/go-sql-driver/mysql"
)

type MySQLStore struct {
	db *sql.DB
}

var ErrNotFound = errors.New("record not found")
var ErrDuplicate = errors.New("record already exists")

// UserStore 定义数据存储的接口
type UserStore interface {
	CreateUser(ctx context.Context, u *model.User) error
	GetUserByEmail(ctx context.Context, email string) (*model.User, error)
}

// 确保 MySQLStore 实现了 Store 接口
var _ UserStore = (*MySQLStore)(nil)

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
