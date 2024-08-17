// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package book

import (
	"context"

	"jwz_easy/app/api/admin/book/v1"
)

type IBookV1 interface {
	BookList(ctx context.Context, req *v1.BookListReq) (res *v1.BookListRes, err error)
	BookDetail(ctx context.Context, req *v1.BookDetailReq) (res *v1.BookDetailRes, err error)
	BookCreate(ctx context.Context, req *v1.BookCreateReq) (res *v1.BookCreateRes, err error)
	BookSave(ctx context.Context, req *v1.BookSaveReq) (res *v1.BookSaveRes, err error)
	BookDel(ctx context.Context, req *v1.BookDelReq) (res *v1.BookDelRes, err error)
	UpdateBookDetail(ctx context.Context, req *v1.UpdateBookDetailReq) (res *v1.UpdateBookDetailRes, err error)
	CollectWebs(ctx context.Context, req *v1.CollectWebsReq) (res *v1.CollectWebsRes, err error)
	Tags(ctx context.Context, req *v1.TagsReq) (res *v1.TagsRes, err error)
	Categories(ctx context.Context, req *v1.CategoriesReq) (res *v1.CategoriesRes, err error)
	RecentlyRead(ctx context.Context, req *v1.RecentlyReadReq) (res *v1.RecentlyReadRes, err error)
	BookPv(ctx context.Context, req *v1.BookPvReq) (res *v1.BookPvRes, err error)
	BookDownload(ctx context.Context, req *v1.BookDownloadReq) (res *v1.BookDownloadRes, err error)
	BookDownloadDel(ctx context.Context, req *v1.BookDownloadDelReq) (res *v1.BookDownloadDelRes, err error)
	BookDownloadChapter(ctx context.Context, req *v1.BookDownloadChapterReq) (res *v1.BookDownloadChapterRes, err error)
	BookDownloadChapterDel(ctx context.Context, req *v1.BookDownloadChapterDelReq) (res *v1.BookDownloadChapterDelRes, err error)
	BookDownloadChapterCreate(ctx context.Context, req *v1.BookDownloadChapterCreateReq) (res *v1.BookDownloadChapterCreateRes, err error)
	BookDownloadChapterSave(ctx context.Context, req *v1.BookDownloadChapterSaveReq) (res *v1.BookDownloadChapterSaveRes, err error)
	BookSource(ctx context.Context, req *v1.BookSourceReq) (res *v1.BookSourceRes, err error)
	BookSourceDetail(ctx context.Context, req *v1.BookSourceDetailReq) (res *v1.BookSourceDetailRes, err error)
	BookSourceDelete(ctx context.Context, req *v1.BookSourceDeleteReq) (res *v1.BookSourceDeleteRes, err error)
	BookSourceCreate(ctx context.Context, req *v1.BookSourceCreateReq) (res *v1.BookSourceCreateRes, err error)
	BookSourceUpdate(ctx context.Context, req *v1.BookSourceUpdateReq) (res *v1.BookSourceUpdateRes, err error)
	BookSourceChapters(ctx context.Context, req *v1.BookSourceChaptersReq) (res *v1.BookSourceChaptersRes, err error)
	BookSourceChapterContent(ctx context.Context, req *v1.BookSourceChapterContentReq) (res *v1.BookSourceChapterContentRes, err error)
	Recommend(ctx context.Context, req *v1.RecommendReq) (res *v1.RecommendRes, err error)
	RecommendCreate(ctx context.Context, req *v1.RecommendCreateReq) (res *v1.RecommendCreateRes, err error)
	RecommendUpdate(ctx context.Context, req *v1.RecommendUpdateReq) (res *v1.RecommendUpdateRes, err error)
	RecommendDel(ctx context.Context, req *v1.RecommendDelReq) (res *v1.RecommendDelRes, err error)
}
