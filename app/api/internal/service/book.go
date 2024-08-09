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
		// GetCover 获取封面
		GetCover(ctx context.Context, book entity.Book) string
		// DetailWithCache 从缓存中获取详情
		DetailWithCache(ctx context.Context, input model.BookDetailInput, refresh bool) (*model.Book, error)
		// ChaptersSource 获取章节目录
		ChaptersSource(ctx context.Context, input model.BookChapterSourceIntput) (*model.BookChapterSourceOutput, error)
		// CacheRankWithNew 缓存新书排行榜
		CacheRankWithNew(ctx context.Context, input model.CacheRankInput) (*model.CacheRankOutput, error)
		// CacheRankWithUpdate 缓存更新排行榜
		CacheRankWithUpdate(ctx context.Context, input model.CacheRankInput) (*model.CacheRankOutput, error)
		// CacheRankWithRecommend 缓存推荐数据
		CacheRankWithRecommend(ctx context.Context, input model.CacheRankInput) (*model.CacheRankOutput, error)
		// CacheRankWithFinish 缓存完本数据
		CacheRankWithFinish(ctx context.Context, input model.CacheRankInput) (*model.CacheRankOutput, error)
		// RankList 排行榜
		RankList(ctx context.Context, input model.RankInput) (*model.RankOutput, error)
		UpdateWithId(ctx context.Context, input model.BookUpdateInput) error
		Delete(ctx context.Context, input model.BookDelInput) error
		Save(ctx context.Context, input model.BookSaveInput) error
		// SaveBookToDisk 保存数据到本地
		SaveBookToDisk(ctx context.Context, input model.SaveBookToDiskInput) (*model.SaveBookToDiskOutput, error)
		// DownloadBookPath 下载章节的文件路径
		DownloadBookPath(ctx context.Context, input model.DownloadBookPath) string
		// SaveBookChapters 保存书籍下载章节位置
		SaveBookChapters(ctx context.Context, input model.SaveBookChapterInput) error
		// SaveBook 保存书籍信息
		SaveBook(ctx context.Context, input model.SaveBookInput) (*model.SaveBookOutput, error)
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
