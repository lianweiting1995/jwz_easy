// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/entity"
)

type (
	ICategory interface {
		// List 获取分类列表
		List(ctx context.Context, input model.CategoryListInput) (map[uint]model.CategoryListOutput, error)
		Save(ctx context.Context, input model.CategoryCreateInput) (*model.CategoryCreateOutput, error)
		BatchSave(ctx context.Context, inputs []model.CategoryCreateInput) error
		// GetSexCateWithCache 获取分类且进行缓存
		GetSexCateWithCache(ctx context.Context, input model.GetCateInput) ([]entity.Category, error)
	}
)

var (
	localCategory ICategory
)

func Category() ICategory {
	if localCategory == nil {
		panic("implement not found for interface ICategory, forgot register?")
	}
	return localCategory
}

func RegisterCategory(i ICategory) {
	localCategory = i
}
