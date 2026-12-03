package service

import (
	"context"
	"errors"
	"goserver/internal/model"
	"goserver/internal/store"
)

type CategoryService struct {
	store store.CategoryStore
}

func NewCategoryService(s store.CategoryStore) *CategoryService {
	return &CategoryService{store: s}
}

// * 创建分类
func (s *CategoryService) CreateCategory(ctx context.Context, c *model.MaterialCategory) error {
	if c.Name == "" {
		return errors.New("name are required")
	}
	if c.Source == "" {
		c.Source = "user"
	}

	return s.store.CreateCategory(ctx, c)
}

// * 更新分类
func (s *CategoryService) UpdateCategory(ctx context.Context, c *model.MaterialCategory) error {
	if c.Name == "" {
		return errors.New("name are required")
	}
	return s.store.UpdateCategory(ctx, c)
}

// * 删除分类
func (s *CategoryService) DeleteCategory(ctx context.Context, id int) error {
	// 检查子类
	hasSub, err := s.store.HasSubCategories(ctx, id)
	if err != nil {
		return err
	}
	if hasSub {
		return errors.New("cannot delete category with subcategories")
	}

	// 检查关联材料
	count, err := s.store.CountMaterialsByCategory(ctx, id)
	if err != nil {
		return err
	}
	if count > 0 {
		return errors.New("cannot delete category with associated materials")
	}

	ok, err := s.store.DeleteCategory(ctx, id)
	if err != nil {
		return err
	}
	if !ok {
		return store.ErrNotFound
	}

	return nil
}

// * 获取树形分类
func (s *CategoryService) GetCategoryTree(ctx context.Context, locale string, withCount bool) ([]*model.MaterialCategory, error) {
	if locale == "" {
		locale = "zh"
	}

	// 获取扁平分类
	flatCategories, err := s.store.ListAllCategories(ctx, locale, withCount)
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

	// 子树累计材料数：父节点 = 自身直接关联数 + 所有后代分类的材料数
	// 仅在 withCount=true 时计算，避免未请求计数时也返回 0 值字段
	if withCount {
		for _, root := range roots {
			aggregateMaterialCount(root)
		}
	}

	return roots, nil
}

// aggregateMaterialCount 递归累加子树材料数，返回该节点子树的合计
func aggregateMaterialCount(node *model.MaterialCategory) int {
	total := 0
	if node.DirectMaterialCount != nil {
		total = *node.DirectMaterialCount
	}
	for _, child := range node.Children {
		total += aggregateMaterialCount(child)
	}
	node.MaterialCount = &total
	return total
}

// * 获取分类详情
func (s *CategoryService) GetCategoryByID(ctx context.Context, id int, locale string) (*model.MaterialCategory, error) {
	return s.store.GetCategoryByID(ctx, id, locale)
}
