package store_test

import (
	"context"
	"os"
	"testing"
	"time"

	"goserver/internal/model"
	"goserver/internal/store"
)

// 这是一个集成测试，需要真实数据库（在环境变量中配置）
func TestAssetStore(t *testing.T) {
	dsn := os.Getenv("DB_DSN_TEST")
	if dsn == "" {
		t.Skip("跳过测试：未设置 DB_DSN_TEST 环境变量")
	}

	s, err := store.NewMySQLStore(dsn)
	if err != nil {
		t.Fatalf("failed to connect db: %v", err)
	}

	ctx := context.Background()

	c := &model.AssetTag{
		Name: "测试分类_" + time.Now().Format("150405"), // 防止唯一键冲突
	}

	// 测试创建
	err = s.CreateTag(ctx, c)
	if err != nil {
		t.Fatalf("failed to create tag: %v", err)
	}
	if c.ID == 0 {
		t.Error("expected ID > 0, got 0")
	}
}
