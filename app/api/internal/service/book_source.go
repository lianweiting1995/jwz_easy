// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"jwz_easy/app/api/internal/model"

	"golang.org/x/net/context"
)

type (
	IBookSource interface {
		// UpdateWithId update content with id
		UpdateWithId(ctx context.Context, input model.BookSourceUpdateWithIdInput) error
		// GetCollectSourceData 获取采集资源的数据
		GetCollectSources(ctx context.Context, input model.GetCollectSourcesInput) (*model.GetCollectSourcesOutput, error)
	}
)

var (
	localBookSource IBookSource
)

func BookSource() IBookSource {
	if localBookSource == nil {
		panic("implement not found for interface IBookSource, forgot register?")
	}
	return localBookSource
}

func RegisterBookSource(i IBookSource) {
	localBookSource = i
}
