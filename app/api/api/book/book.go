// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package book

import (
	"context"

	"jwz_easy/app/api/api/book/v1"
)

type IBookV1 interface {
	BookList(ctx context.Context, req *v1.BookListReq) (res *v1.BookListRes, err error)
	BookDetail(ctx context.Context, req *v1.BookDetailReq) (res *v1.BookDetailRes, err error)
	Sources(ctx context.Context, req *v1.SourcesReq) (res *v1.SourcesRes, err error)
	UpdateBookList(ctx context.Context, req *v1.UpdateBookListReq) (res *v1.UpdateBookListRes, err error)
	RecommendBookList(ctx context.Context, req *v1.RecommendBookListReq) (res *v1.RecommendBookListRes, err error)
	NewBookList(ctx context.Context, req *v1.NewBookListReq) (res *v1.NewBookListRes, err error)
	FinishBookList(ctx context.Context, req *v1.FinishBookListReq) (res *v1.FinishBookListRes, err error)
	RankList(ctx context.Context, req *v1.RankListReq) (res *v1.RankListRes, err error)
	BookUpdate(ctx context.Context, req *v1.BookUpdateReq) (res *v1.BookUpdateRes, err error)
	AlterSource(ctx context.Context, req *v1.AlterSourceReq) (res *v1.AlterSourceRes, err error)
	Content(ctx context.Context, req *v1.ContentReq) (res *v1.ContentRes, err error)
	ContentSave(ctx context.Context, req *v1.ContentSaveReq) (res *v1.ContentSaveRes, err error)
	Directory(ctx context.Context, req *v1.DirectoryReq) (res *v1.DirectoryRes, err error)
	BookFeedback(ctx context.Context, req *v1.BookFeedbackReq) (res *v1.BookFeedbackRes, err error)
	SearchRecommend(ctx context.Context, req *v1.SearchRecommendReq) (res *v1.SearchRecommendRes, err error)
}
