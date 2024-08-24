package book

import (
	"context"
	"errors"
	"fmt"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/event"
	"jwz_easy/app/api/internal/global"
	"jwz_easy/app/api/internal/helper"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/entity"
	"jwz_easy/app/api/internal/service"
	"strings"
	"time"

	"jwz_easy/app/api/api/book/v1"
)

func (c *ControllerV1) Directory(ctx context.Context, req *v1.DirectoryReq) (res *v1.DirectoryRes, err error) {
	sourceEncodeId := req.SourceId

	// 解析ID，判断ID是否异常
	sourceId, err := global.IdConfuse.Decode(sourceEncodeId)
	if err != nil {
		return nil, gerror.Cause(err)
	}

	// 解析书籍ID
	var bookId int64
	if req.BookId != "" {
		bookId, _ = global.IdConfuse.Decode(req.BookId)
	}

	if bookId > 0 {
		var book entity.Book
		err = dao.Book.Ctx(ctx).Where("id = ?", bookId).Scan(&book)
		if err == nil {
			chapters, err := service.BookChapter().ChapterListWithBook(ctx, model.ChapterListWithBookInput{
				Book: &book,
			})
			if err == nil && len(chapters) > 0 {
				return &v1.DirectoryRes{
					Items: helper.Iterate[model.BookChapter, v1.BookChapter](chapters, func(chapter model.BookChapter) v1.BookChapter {
						return v1.BookChapter{
							Name:  chapter.Title,
							Index: chapter.Index + 1,
							Path:  chapter.Path,
						}
					}),
					LastUpdated: book.LastUpdateAt.String(),
				}, nil
			}
		}
	}

	// 前置拦截器，判断链接是否异常
	if errVal := getSourceErr(ctx, int(sourceId)); errVal != nil {
		return
	}

	defer func() {
		if err != nil && strings.Contains(err.Error(), "Client.Timeout exceeded") {
			_ = pushSourceErr(ctx, int(sourceId), err)
		}
	}()

	// 获取源信息
	sourceResult, err := service.Book().ChaptersSource(ctx, model.BookChapterSourceIntput{
		BookSourceId: int(sourceId),
	})
	if err != nil {
		return
	}

	// 最后的更新时间
	updatedAt := sourceResult.LastUpdate

	// 是否进行请求
	isRequest := true

	// 格式化章节数据
	chapters := sourceResult.Chapters
	if len(chapters) > 0 && (sourceResult.IsFinish || time.Now().Sub(sourceResult.LastCollect) < time.Hour*24) {
		isRequest = false
	}

	if isRequest {
		requestUrl, err := service.CollectWeb().FormatRequestUrl(ctx, model.FormatRequestInput{
			Url:          sourceResult.Url,
			CollectWebId: int(sourceResult.CollectWebId),
		})
		if err != nil {
			return nil, gerror.Cause(err)
		}
		contentResult, err := service.Collect().AnalysisBookData(ctx, model.AnalysisBookInput{
			Url:           requestUrl,
			Rules:         sourceResult.Rule,
			CustomRules:   sourceResult.CustomRule,
			IsProxy:       sourceResult.IsProxy,
			LastPageIndex: sourceResult.LastPageIndex,
		})
		if err != nil {
			return nil, gerror.Cause(err)
		}

		updatedAt = gtime.New(contentResult.LastUpdate)
		chapters = service.BookSource().UniqueChapter(ctx, chapters, contentResult.Chapters...)
		// 触发书籍数据更新
		_ = global.Event.Process(event.BookSourceEvent, event.BookSourcePayload{
			SourceId:      int(sourceId),
			Chapter:       chapters,
			LastPageIndex: contentResult.LastPageIndex,
			Date:          time.Now(),
			BookId:        sourceResult.BookId,
			Uri:           contentResult.LastRequestUri,
			LastUpdateAt:  contentResult.LastUpdate,
		}, false)
	}

	// 排重
	chapters = helper.ObjSort[model.Chapter, string](helper.Unique[model.Chapter, string](chapters, func(item model.Chapter) string {
		return item.Url
	}), func(t model.Chapter) string {
		return t.Url
	})

	var items []v1.BookChapter
	for index, val := range chapters {
		items = append(items, v1.BookChapter{
			Name:  val.Name,
			Index: index + 1,
		})
	}

	return &v1.DirectoryRes{
		Items:       items,
		LastUpdated: updatedAt.String(),
	}, nil
}

// sourceErrKey 获取错误缓存key
func sourceErrKey(sourceId int) string {
	return fmt.Sprintf("err:book_source:%d", sourceId)
}

// getSourceErr 检测错误缓存,避免重复请求
func getSourceErr(ctx context.Context, sourceId int) error {
	key := sourceErrKey(sourceId)
	v, err := g.Redis().Get(ctx, key)
	if err != nil {
		return err
	}
	if v.IsEmpty() {
		return nil
	}

	return errors.New(v.String())
}

// pushSourceErr 加入错误缓存
func pushSourceErr(ctx context.Context, sourceId int, err error) error {
	key := sourceErrKey(sourceId)
	return g.Redis().SetEX(ctx, key, err.Error(), 120)
}
