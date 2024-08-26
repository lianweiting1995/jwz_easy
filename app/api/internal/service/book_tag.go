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
	IBookTag interface {
		GetTagWithCache(ctx context.Context, input model.GetCacheTagInput) (*model.GetCacheTagOutput, error)
		CleanCache(ctx context.Context, input model.TagCleanCacheInput) error
		TagBookKey(tagId uint, sex int) string
	}
)

var (
	localBookTag IBookTag
)

func BookTag() IBookTag {
	if localBookTag == nil {
		panic("implement not found for interface IBookTag, forgot register?")
	}
	return localBookTag
}

func RegisterBookTag(i IBookTag) {
	localBookTag = i
}
