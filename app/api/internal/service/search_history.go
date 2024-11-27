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
	ISearchHistory interface {
		// Push 投递检索
		Push(ctx context.Context, input model.SearchInput) error
	}
)

var (
	localSearchHistory ISearchHistory
)

func SearchHistory() ISearchHistory {
	if localSearchHistory == nil {
		panic("implement not found for interface ISearchHistory, forgot register?")
	}
	return localSearchHistory
}

func RegisterSearchHistory(i ISearchHistory) {
	localSearchHistory = i
}
