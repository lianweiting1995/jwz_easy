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
		// PushGoFund 将数据填充到GoFund
		PushGoFund(ctx context.Context, input model.PushGofundInput) error
		// AnalysisBookData 解析网站信息
		AnalysisBookData(ctx context.Context, input model.AnalysisBookInput) (output *model.AnalysisBookOutput, err error)
		// Content 获取章节内容
		Content(ctx context.Context, input model.CollectContentInput) (*model.CollectContentOutput, error)
		GetContent(ctx context.Context, input model.CollectContentInput) ([]byte, error)
		// ContentWithSourceId 根据资源ID获取章节信息
		ContentWithSourceId(ctx context.Context, input model.CollectContentWithSourceInput) (*model.CollectContentWithSourceOutput, error)
		ClientRequest(ctx context.Context, uri string, method string) ([]byte, int, error)
		BookInfoWithId(ctx context.Context, input model.BookDataInput) (*model.BookDataOutput, error)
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
