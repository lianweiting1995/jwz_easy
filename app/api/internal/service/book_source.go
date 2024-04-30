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
