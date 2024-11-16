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
		BookSourceDetail(ctx context.Context, input model.BookSourceDetailInput) (*model.BookSourceDetailOutput, error)
		// UpdateWithId update content with id
		UpdateWithId(ctx context.Context, input model.BookSourceUpdateWithIdInput) error
		// GetCollectSources 获取采集资源的数据
		GetCollectSources(ctx context.Context, input model.GetCollectSourcesInput) (*model.GetCollectSourcesOutput, error)
		// UniqueChapter 章节排重
		UniqueChapter(ctx context.Context, chapters []model.Chapter, appendChapter ...model.Chapter) []model.Chapter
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
