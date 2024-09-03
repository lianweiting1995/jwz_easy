package book

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/composer/storage"
	book2 "jwz_easy/app/api/internal/const/book"
	"jwz_easy/app/api/internal/dao"
	err2 "jwz_easy/app/api/internal/err"
	"jwz_easy/app/api/internal/helper"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/do"
	"jwz_easy/app/api/internal/model/entity"
	"jwz_easy/app/api/internal/service"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type sBookChapter struct {
}

func init() {
	service.RegisterBookChapter(NewBookChapter())
}

func NewBookChapter() service.IBookChapter {
	return &sBookChapter{}
}

func (s *sBookChapter) ChapterListWithBook(ctx context.Context, input model.ChapterListWithBookInput) ([]model.BookChapter, error) {
	if input.Book == nil {
		err := dao.Book.Ctx(ctx).Where("id = ?", input.BookId).Scan(&input.Book)
		if err != nil {
			return nil, gerror.Cause(err)
		}
	}

	var chapters []model.BookChapter
	err := json.Unmarshal([]byte(input.Book.DownloadChapters), &chapters)

	// 章节排序
	slices.SortFunc(chapters, func(a, b model.BookChapter) int {
		return a.Index - b.Index
	})

	return chapters, gerror.Cause(err)
}

// CreateBookChapterContent 新增章节数据
func (s *sBookChapter) CreateBookChapterContent(ctx context.Context, input model.CreateBookChapterContentInput) (*model.SaveBookToDiskOutput, error) {
	// 处理章节特殊名称
	input.ChapterName = formatChapterName(input.ChapterName)

	// 获取保存书籍的路径
	path := g.Cfg().MustGet(ctx, "book.download_path").String()
	path = strings.TrimRight(path, "/")
	relatePath := s.DownloadBookPath(ctx, model.DownloadBookPath{
		Id:          input.Id,
		Title:       input.Title,
		ChapterName: input.ChapterName,
		Index:       input.Index,
	})
	local := storage.NewStorage(storage.NewILocal())
	err := local.Save(ctx, bytes.NewReader(input.Data), fmt.Sprintf("%s/%s", path, relatePath))
	if err != nil {
		return nil, gerror.Cause(err)
	}

	err = s.SaveBookChapters(ctx, model.SaveBookChapterInput{
		BookId:      input.Id,
		ChapterName: input.ChapterName,
		Index:       input.Index,
		Path:        relatePath,
	})

	return &model.SaveBookToDiskOutput{
		RelatePath: relatePath,
	}, gerror.Cause(err)
}

// 格式化章节名称
func formatChapterName(chapterName string) string {
	chapterName = strings.ReplaceAll(chapterName, "/", "_")
	chapterName = strings.ReplaceAll(chapterName, `'`, `’`)

	return chapterName
}

// DownloadBookPath 下载章节的文件路径
func (s *sBookChapter) DownloadBookPath(ctx context.Context, input model.DownloadBookPath) string {
	return fmt.Sprintf("%08d-%s/%04d-%s.txt", input.Id, input.Title, input.Index, formatChapterName(input.ChapterName))
}

// GetBookChapterContent 获取章节内容
func (s *sBookChapter) GetBookChapterContent(ctx context.Context, input model.GetBookChapterContentInput) ([]byte, error) {
	var book entity.Book
	err := dao.Book.Ctx(ctx).Where("id = ?", input.BookId).Scan(&book)
	if err != nil {
		return nil, gerror.Cause(err)
	}
	var chapters []model.BookChapter
	err = json.Unmarshal([]byte(book.DownloadChapters), &chapters)
	if err != nil {
		return nil, gerror.Cause(err)
	}
	chapter := helper.Search(chapters, func(chapter model.BookChapter) bool {
		return chapter.Index == input.Index
	})
	if chapter == nil {
		return nil, err2.BookChapterNotExists
	}

	path := g.Cfg().MustGet(ctx, "book.download_path").String()
	path = strings.TrimRight(path, "/")
	fullPath := fmt.Sprintf("%s/%s", path, chapter.Path)
	fp, err := os.Stat(fullPath)
	if err != nil {
		return nil, gerror.Cause(err)
	}
	if fp.IsDir() {
		return nil, gerror.New("current path is dir")
	}
	data, err := os.ReadFile(fullPath)

	return data, gerror.Cause(err)
}

// GetBookChapterContentWithPath 根据路径获取章节内容
func (s *sBookChapter) GetBookChapterContentWithPath(ctx context.Context, input model.GetPathContentInput) ([]byte, error) {
	path := g.Cfg().MustGet(ctx, "book.download_path").String()
	path = strings.TrimRight(path, "/")
	fullPath := fmt.Sprintf("%s/%s", path, input.Path)
	fp, err := os.Stat(fullPath)
	if err != nil {
		return nil, gerror.Cause(err)
	}
	if fp.IsDir() {
		return nil, gerror.New("current path is dir")
	}
	data, err := os.ReadFile(fullPath)

	return data, gerror.Cause(err)
}

// SaveBookChapters 保存书籍下载章节位置
func (s *sBookChapter) SaveBookChapters(ctx context.Context, input model.SaveBookChapterInput) error {
	_, err := g.DB().Update(ctx, "book",
		fmt.Sprintf("download_chapters = JSON_ARRAY_APPEND(download_chapters, '$', JSON_OBJECT('index', %d, 'title', '%s', 'path', '%s'))", input.Index, input.ChapterName, input.Path),
		fmt.Sprintf("id = %d", input.BookId))

	return gerror.Cause(err)
}

// SaveBookChapterContent 更新本地章节内容
func (s *sBookChapter) SaveBookChapterContent(ctx context.Context, input model.SaveBookChapterContentInput) (*model.SaveBookChapterContentOutput, error) {
	var book entity.Book
	err := dao.Book.Ctx(ctx).Where("id = ?", input.BookId).
		Fields("id", "title").
		Scan(&book)
	if err != nil {
		return nil, gerror.Cause(err)
	}
	input.ChapterName = formatChapterName(input.ChapterName)
	path := g.Cfg().MustGet(ctx, "book.download_path").String()
	path = strings.TrimRight(path, "/")
	relatePath := s.DownloadBookPath(ctx, model.DownloadBookPath{
		Id:          int(input.BookId),
		Title:       book.Title,
		ChapterName: input.ChapterName,
		Index:       input.Index,
	})
	local := storage.NewStorage(storage.NewILocal())
	err = local.Save(ctx, bytes.NewReader(input.Data), fmt.Sprintf("%s/%s", path, relatePath))

	return &model.SaveBookChapterContentOutput{
		RelatePath: relatePath,
	}, nil
}

// DelBookChapterContent 删除章节数据
func (s *sBookChapter) DelBookChapterContent(ctx context.Context, input model.DelBookChapterContentInput) error {
	var book entity.Book
	err := dao.Book.Ctx(ctx).Where("id = ?", input.BookId).Scan(&book)
	if err != nil {
		return gerror.Cause(err)
	}
	var chapters []model.BookChapter
	err = json.Unmarshal([]byte(book.DownloadChapters), &chapters)
	if err != nil {
		return gerror.Cause(err)
	}
	chapter := helper.Search(chapters, func(chapter model.BookChapter) bool {
		return chapter.Index == input.Index
	})

	path := g.Cfg().MustGet(ctx, "book.download_path").String()
	path = strings.TrimRight(path, "/")
	relatePath := s.DownloadBookPath(ctx, model.DownloadBookPath{
		Id:          int(input.BookId),
		Title:       book.Title,
		ChapterName: chapter.Title,
		Index:       input.Index,
	})
	err = os.Remove(fmt.Sprintf("%s/%s", path, relatePath))
	if err != nil {
		return gerror.Cause(err)
	}

	// 移除某个节点
	chapters = slices.DeleteFunc(chapters, func(chapter model.BookChapter) bool {
		return chapter.Index == input.Index
	})
	data, err := json.Marshal(chapters)
	if err == nil {
		_, err = dao.Book.Ctx(ctx).Where("id = ?", input.BookId).Update(do.Book{
			DownloadChapters: data,
		})
	}

	return gerror.Cause(err)
}

// CleanBookChapterContent 删除书籍下的所有的章节
func (s *sBookChapter) CleanBookChapterContent(ctx context.Context, input model.CleanBookChapterContentInput) error {
	var book entity.Book
	err := dao.Book.Ctx(ctx).Where("id = ?", input.BookId).
		Fields("id", "title").
		Scan(&book)
	if err != nil {
		return gerror.Cause(err)
	}
	path := g.Cfg().MustGet(ctx, "book.download_path").String()
	path = strings.TrimRight(path, "/")
	relatePath := s.DownloadBookPath(ctx, model.DownloadBookPath{
		Id:          int(input.BookId),
		Title:       book.Title,
		ChapterName: "",
		Index:       0,
	})
	// 获取下载的书籍目录
	bookDir := filepath.Dir(fmt.Sprintf("%s/%s", path, relatePath))
	fp, err := os.Stat(bookDir)
	if err != nil {
		return gerror.Cause(err)
	}
	if fp.IsDir() {
		err = os.RemoveAll(bookDir)
		if err != nil {
			return gerror.Cause(err)
		}
	} else {
		return gerror.New("save path is not dir")
	}
	_, err = dao.Book.Ctx(ctx).Where("id = ?", input.BookId).Update(do.Book{
		DownloadChapters:     "[]",
		IsDownload:           book2.IsDownloadWait,
		DownloadBookSourceId: input.NextDownloadSourceId,
	})

	return gerror.Cause(err)
}
