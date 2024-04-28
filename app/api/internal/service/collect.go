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
		// Content 获取内容
		Content(ctx context.Context, input model.CollectContentInput) (*model.CollectContentOutput, error)
		Chapters(ctx context.Context, input model.CollectChapterInput) (*model.CollectChapterOutput, error)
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
