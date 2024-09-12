package book

import (
	"context"
	"errors"
	"fmt"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"
	"jwz_easy/app/api/api/book/v1"
	event2 "jwz_easy/app/api/internal/composer/event"
	"jwz_easy/app/api/internal/const/book_log"
	"jwz_easy/app/api/internal/dao"
	err2 "jwz_easy/app/api/internal/err"
	"jwz_easy/app/api/internal/event"
	"jwz_easy/app/api/internal/global"
	"jwz_easy/app/api/internal/helper"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/entity"
	"jwz_easy/app/api/internal/service"
	"strconv"
	"strings"
	"time"
)

func (c *ControllerV1) Content(ctx context.Context, req *v1.ContentReq) (res *v1.ContentRes, err error) {
	bookSourceId, err := global.IdConfuse.Decode(req.BookSourceId)
	if err != nil {
		return
	}

	bookId, err := global.IdConfuse.Decode(req.BookId)
	if err != nil {
		return
	}

	go func() {
		// 添加监听事件
		_ = event2.NewEvent().Process(event.BookLogEvent, event.BookLogPayload{
			BookId:       uint(bookId),
			FromAnalysis: book_log.SourceLocal,
			Date:         time.Now().Format(time.DateOnly),
			Hour:         strconv.Itoa(gtime.Now().Hour()),
		}, false)
	}()

	//// 直接从本地获取数据，且非强制刷新
	//if req.IsForce == 0 {
	//	result, err := getResultWithBook(ctx, uint(bookId), req.Index-1)
	//	if err == nil {
	//		return result, err
	//	}
	//	err = nil
	//}

	// 从网络获取数据
	result, err := service.Collect().ContentWithSourceId(ctx, model.CollectContentWithSourceInput{
		SourceId:       int(bookSourceId),
		Index:          req.Index,
		IsForceRefresh: req.IsForce == 1,
	})
	if err != nil {
		if errors.Is(err, err2.ChapterNotExists) {
			return nil, err2.BookChapterNotExists
		}
		return
	}

	var (
		last *v1.Chapter
		next *v1.Chapter
	)

	if result.LastChapter != nil {
		last = &v1.Chapter{
			Name:  result.LastChapter.Name,
			Index: int(result.LastChapter.Index),
		}
	}

	if result.NextChapter != nil {
		next = &v1.Chapter{
			Name:  result.NextChapter.Name,
			Index: int(result.NextChapter.Index),
		}
	}

	encodeBookId, err := global.IdConfuse.Encode(int64(result.BookId))
	if err != nil {
		return
	}

	return &v1.ContentRes{
		Content:     handleContent(string(result.Content)),
		NextChapter: next,
		LastChapter: last,
		Name:        result.Name,
		Analysis: v1.Analysis{
			Count: result.Count,
			Index: req.Index,
		},
		BookId: encodeBookId,
	}, nil
}

func handleContent(contentStr string) []string {
	content := strings.Split(contentStr, "\n")
	var contents []string
	for _, val := range content {
		str := strings.Trim(val, "　")
		str = strings.Trim(str, " ")
		if str == "" {
			continue
		}
		contents = append(contents, str)
	}

	return contents
}

func getResultWithBook(ctx context.Context, bookId uint, index int) (*v1.ContentRes, error) {
	var book entity.Book
	err := dao.Book.Ctx(ctx).Cache(gdb.CacheOption{
		Name:     fmt.Sprintf("book_detail:%d", bookId),
		Duration: 30 * time.Minute,
		Force:    true,
	}).Where("id = ?", bookId).Scan(&book)
	if err != nil {
		return nil, gerror.Cause(err)
	}
	chapters, err := service.BookChapter().ChapterListWithBook(ctx, model.ChapterListWithBookInput{
		Book: &book,
	})
	if err != nil {
		return nil, gerror.Cause(err)
	}

	chaptersMap := helper.Map[model.BookChapter, int, *model.BookChapter](chapters, func(item model.BookChapter, result map[int]*model.BookChapter) {
		result[item.Index] = &model.BookChapter{
			Title: item.Title,
			Index: item.Index,
			Path:  item.Path,
		}
	})
	chapter, ok := chaptersMap[index]
	if !ok {
		return nil, gerror.New("章节不存在")
	}
	content, err := service.BookChapter().GetBookChapterContentWithPath(ctx, model.GetPathContentInput{
		Path: chapter.Path,
	})
	if err != nil {
		return nil, gerror.Cause(err)
	}
	var lastChapter, nextChapter *v1.Chapter
	if c, ok := chaptersMap[index-1]; ok {
		lastChapter = &v1.Chapter{
			Name:  c.Title,
			Index: index - 1,
		}
	}
	if c, ok := chaptersMap[index+1]; ok {
		nextChapter = &v1.Chapter{
			Name:  c.Title,
			Index: index + 1,
		}
	}

	encodeBookId, err := global.IdConfuse.Encode(int64(bookId))
	if err != nil {
		return nil, gerror.Cause(err)
	}
	contentLine := handleContent(string(content))
	if len(contentLine) < 10 {
		return nil, gerror.New("line is less 10")
	}

	return &v1.ContentRes{
		Content:     contentLine,
		NextChapter: nextChapter,
		LastChapter: lastChapter,
		Name:        chapter.Title,
		Analysis: v1.Analysis{
			Count: len(chapters),
			Index: index,
		},
		BookId: encodeBookId,
	}, nil
}
