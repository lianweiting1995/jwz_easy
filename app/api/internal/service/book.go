// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/entity"

	"golang.org/x/net/context"
)

type (
	IBook interface {
		List(ctx context.Context, input model.BookListInput) (*model.BookListOutput, error)
		FormatBooks(ctx context.Context, eBooks []entity.Book) ([]model.Book, error)
		Detail(ctx context.Context, input model.BookDetailInput) (*model.Book, error)
		// ChaptersSource 获取章节目录
		ChaptersSource(ctx context.Context, input model.BookChapterSourceIntput) (*model.BookChapterSourceOutput, error)
		// BookListWithRecommend 获取推荐列表
		BookListWithRecommend(ctx context.Context, input model.BookListTabInput) (*model.BookListTabOutput, error)
		// BookListWithNew 获取最新更新的数据
		BookListWithNew(ctx context.Context, input model.BookListTabInput) (*model.BookListTabOutput, error)
		// BookListWithFinish 获取完结的书籍列表
		BookListWithFinish(ctx context.Context, input model.BookListTabInput) (*model.BookListTabOutput, error)
		Delete(ctx context.Context, input model.BookDelInput) error
	}
)

var (
	localBook IBook
)

func Book() IBook {
	if localBook == nil {
		panic("implement not found for interface IBook, forgot register?")
	}
	return localBook
}

func RegisterBook(i IBook) {
	localBook = i
}
