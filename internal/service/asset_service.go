package service

import (
	"context"
	"errors"
	"goserver/internal/model"
	"goserver/internal/store"

	"github.com/go-sql-driver/mysql"
)

type AssetService struct {
	store store.AssetStore
}

func NewAssetService(s store.AssetStore) *AssetService {
	return &AssetService{store: s}
}

// ! ----- 标签相关 -----

// * 创建标签
func (s *AssetService) CreateTag(ctx context.Context, name string) (*model.AssetTag, error) {
	if name == "" {
		return nil, errors.New("tag name is required")
	}

	tag := &model.AssetTag{Name: name}

	// 调用 Store 落库
	err := s.store.CreateTag(ctx, tag)
	if err != nil {
		return nil, err
	}

	return tag, nil
}

// * 获取标签列表
func (s *AssetService) ListTags(ctx context.Context) ([]model.AssetTag, error) {
	return s.store.ListTags(ctx)
}

// * 删除标签
func (s *AssetService) DeleteTag(ctx context.Context, id int) error {
	ok, err := s.store.DeleteTag(ctx, id)
	if err != nil {
		return err
	}
	if !ok {
		return store.ErrNotFound
	}
	return nil
}

// * 更新标签
func (s *AssetService) UpdateTag(ctx context.Context, id int, name string) (*model.AssetTag, error) {
	if name == "" {
		return nil, errors.New("tag name is required")
	}
	tag := &model.AssetTag{ID: id, Name: name}
	err := s.store.UpdateTag(ctx, tag)
	if err != nil {
		return nil, err
	}
	return tag, nil
}

// ! ----- 素材相关 -----

// * 创建素材
func (s *AssetService) CreateAsset(ctx context.Context, req *model.DesignAsset) (*model.DesignAsset, error) {
	if req.Type == "" {
		req.Type = "other"
	}

	err := s.store.CreateAsset(ctx, req)
	if err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1452 {
			return nil, errors.New("one or more tags do not exist")
		}
		return nil, err
	}
	return req, nil
}

// * 获取素材列表
func (s *AssetService) ListAssets(ctx context.Context, tagIDs []int, assetType, keyword string, page, size int) ([]model.DesignAsset, int, error) {
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 20
	}
	return s.store.ListAssets(ctx, tagIDs, assetType, keyword, page, size)
}

// * 删除素材
func (s *AssetService) DeleteAsset(ctx context.Context, id int) error {
	ok, err := s.store.DeleteAsset(ctx, id)
	if err != nil {
		return err
	}
	if !ok {
		return store.ErrNotFound
	}
	return nil
}

// * 更新素材
func (s *AssetService) UpdateAsset(ctx context.Context, asset *model.DesignAsset) error {
	if asset.Name == "" || asset.FileURL == "" {
		return errors.New("name and fileUrl are required")
	}

	err := s.store.UpdateAsset(ctx, asset)
	if err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1452 {
			return errors.New("one or more tags do not exist")
		}
		return err
	}
	return nil
}
