package listener

import (
	"encoding/json"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/event"
	"jwz_easy/app/api/internal/helper"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/do"
	"jwz_easy/app/api/internal/service"
)

type BookSourceListener struct {
}

func (b BookSourceListener) Handle(ctx context.Context, e event.Event) error {
	var payload event.BookSourcePayload
	err := json.Unmarshal(e.Payload, &payload)
	if err != nil {
		return gerror.Cause(err)
	}

	// 去重+排序
	payload.Chapter = helper.ObjSort[model.Chapter, string](helper.Unique[model.Chapter, string](payload.Chapter, func(item model.Chapter) string {
		return item.Url
	}), func(chapter model.Chapter) string {
		return chapter.Url
	})
	// 最后的章节位置
	chapterLen := len(payload.Chapter)
	lastChapter := payload.Chapter[chapterLen-1].Name

	err = service.BookSource().UpdateWithId(ctx, model.BookSourceUpdateWithIdInput{
		Id:            payload.SourceId,
		LastCollectAt: payload.Date,
		Chapter:       payload.Chapter,
		LastPageIndex: payload.LastPageIndex,
		LastUrl:       payload.Uri,
		LastUpdateAt:  payload.LastUpdateAt,
	})
	if err != nil {
		return gerror.Cause(err)
	}

	isFinish, _ := service.Book().IsFinish(ctx, payload.LastUpdateAt)
	_, err = dao.Book.Ctx(ctx).Where("id = ?", payload.BookId).Update(do.Book{
		LastChapterName: lastChapter,
		LastUpdateAt:    gtime.New(payload.LastUpdateAt),
		ChapterNumber:   chapterLen,
		IsFinish:        isFinish,
	})
	if err != nil {
		return gerror.Cause(err)
	}
	_, err = service.Book().DetailWithCache(ctx, model.BookDetailInput{
		ID: int(payload.BookId),
	}, true)

	return gerror.Cause(err)
}

func (b BookSourceListener) Listener() []event.EventType {
	return []event.EventType{
		event.BookSourceEvent,
	}
}

func NewIBookSourceListener() IListener {
	return BookSourceListener{}
}
