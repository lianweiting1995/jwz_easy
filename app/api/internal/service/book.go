// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/entity"
	"time"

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
		UpdateWithId(ctx context.Context, input model.BookUpdateInput) error
		Delete(ctx context.Context, input model.BookDelInput) error
		// Save 保存
		Save(ctx context.Context, input model.BookSaveInput) error
		// SaveBook 保存书籍信息
		SaveBook(ctx context.Context, input model.SaveBookInput) (*model.SaveBookOutput, error)
		// IsFinish 判断是否完结
		IsFinish(ctx context.Context, t time.Time) (int, bool)
		// DownloadBookCoverWithQueue 封面下载
		DownloadBookCoverWithQueue(ctx context.Context, input model.DownloadCoverInput) error
		// RefreshBookInfoWithQueue 刷新书籍信息
		RefreshBookInfoWithQueue(ctx context.Context, books []entity.Book) error
		// DownloadBookChapterWithQueue 章节下载
		DownloadBookChapterWithQueue(ctx context.Context, books []entity.Book) error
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
	}
	IBookChapter interface {
		ChapterListWithBook(ctx context.Context, input model.ChapterListWithBookInput) ([]model.BookChapter, error)
		// CreateBookChapterContent 新增章节数据
		CreateBookChapterContent(ctx context.Context, input model.CreateBookChapterContentInput) (*model.SaveBookToDiskOutput, error)
		// DownloadBookPath 下载章节的文件路径
		DownloadBookPath(ctx context.Context, input model.DownloadBookPath) string
		// GetBookChapterContent 获取章节内容
		GetBookChapterContent(ctx context.Context, input model.GetBookChapterContentInput) ([]byte, error)
		// GetBookChapterContentWithPath 根据路径获取章节内容
		GetBookChapterContentWithPath(ctx context.Context, input model.GetPathContentInput) ([]byte, error)
		// SaveBookChapters 保存书籍下载章节位置
		SaveBookChapters(ctx context.Context, input model.SaveBookChapterInput) error
		// SaveBookChapterContent 更新本地章节内容
		SaveBookChapterContent(ctx context.Context, input model.SaveBookChapterContentInput) (*model.SaveBookChapterContentOutput, error)
		// DelBookChapterContent 删除章节数据
		DelBookChapterContent(ctx context.Context, input model.DelBookChapterContentInput) error
		// CleanBookChapterContent 删除书籍下的所有的章节
		CleanBookChapterContent(ctx context.Context, input model.CleanBookChapterContentInput) error
		// GetTmpChapterPath 获取章节的临时目录，文件
		GetTmpChapterPath(ctx context.Context, sourceId int, index int, bookName string, chapterName string) (chapterDir string, chapterFile string, err error)
		// DelBookSourceTmpDir 删除临时文件
		DelBookSourceTmpDir(ctx context.Context, sourceId int, bookName string) error
	}
)

var (
	localBook        IBook
	localBookChapter IBookChapter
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

func BookChapter() IBookChapter {
	if localBookChapter == nil {
		panic("implement not found for interface IBookChapter, forgot register?")
	}
	return localBookChapter
}

func RegisterBookChapter(i IBookChapter) {
	localBookChapter = i
}
