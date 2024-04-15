// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"
	"jwz_easy/app/api/internal/model"
)

type (
	ICollect interface {
		// GetBookSource 获取书籍源数据
		GetBookSource(ctx context.Context, input model.GetBookSourceInput) (*model.GetBookSourceOutput, error)
		// SaveBookSource 保存书籍源数据
		SaveBookSource(ctx context.Context, input model.SaveBookSourceInput) error
		// GetBooksWithCategoryId 根据书籍ID获取书籍列表
		GetBooksWithCategoryId(ctx context.Context, input model.GetBooksInput) (*model.GetBooksOutput, error)
		// SaveBooks 保存书籍数据
		SaveBooks(ctx context.Context, input model.SaveBooksInput) (*model.SaveBooksOutput, error)
	}
)

var (
	localCollect ICollect
)

func Collect() ICollect {
	if localCollect == nil {
		panic("implement not found for interface ICollect, forgot register?")
	}
	return localCollect
}

func RegisterCollect(i ICollect) {
	localCollect = i
}
