package store

import (
	"database/sql"
	"errors"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var ErrNotFound = errors.New("record not found")
var ErrDuplicate = errors.New("record already exists")

// ErrTagNotFound 导入包中引用了不存在的标签，且未开启自动创建
var ErrTagNotFound = errors.New("tag does not exist")

type MySQLStore struct {
	db     *sql.DB  // 原生 连接
	gormDB *gorm.DB // GORM 连接
}

func NewMySQLStore(dsn string) (*MySQLStore, error) {
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)

	// 初始化 GORM
	gormDB, err := gorm.Open(mysql.New(mysql.Config{Conn: db}), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	return &MySQLStore{db: db, gormDB: gormDB}, nil
}
