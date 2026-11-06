package service

import (
	"context"
	"goserver/internal/model"
	"goserver/internal/store"
)

type CategoryService struct {
	store store.CategoryStore
}

func NewCategoryService(s store.CategoryStore) *CategoryService {
	return &CategoryService{store: s}
}

// * 获取树形分类
func (s *CategoryService) GetCategoryTree(ctx context.Context, locale string) ([]*model.MaterialCategory, error) {
	if locale == "" {
		locale = "zh"
	}

	// 获取扁平分类
	flatCategories, err := s.store.ListAllCategories(ctx, locale)
	if err != nil {
		return nil, err
	}

	// * 建树
	// ID -> 指针 的映射
	nodeMap := make(map[int]*model.MaterialCategory)
	for i := range flatCategories {
		nodeMap[flatCategories[i].ID] = &flatCategories[i]
	}

	// 子节点挂在父节点上
	roots := make([]*model.MaterialCategory, 0)
	for i := range flatCategories {
		node := &flatCategories[i]
		if node.ParentID == nil {
			// 根节点
			roots = append(roots, node)
		} else {
			// 有父节点，去 map 里找父亲
			if parent, ok := nodeMap[*node.ParentID]; ok {
				parent.Children = append(parent.Children, node)
			}
		}
	}

	return roots, nil
}
