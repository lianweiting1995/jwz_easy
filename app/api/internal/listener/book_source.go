package listener

import (
	"encoding/json"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/event"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/do"
	"jwz_easy/app/api/internal/model/entity"
	"jwz_easy/app/api/internal/service"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"
	"golang.org/x/net/context"
)

type BookSourceListener struct {
}

func (b BookSourceListener) Handle(ctx context.Context, e event.Event) error {
	var payload event.BookSourcePayload
	err := json.Unmarshal(e.Payload, &payload)
	if err != nil {
		return gerror.Cause(err)
	}

	// 最后的章节位置
	chapterLen := len(payload.Chapter)
	lastChapter := ""
	if chapterLen != 0 {
		lastChapter = payload.Chapter[chapterLen-1].Name
	}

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

	var book entity.Book
	err = dao.Book.Ctx(ctx).Where("id = ?", payload.BookId).
		Fields("id", "last_update_at", "cover", "chapter_number").
		Scan(&book)
	if err != nil {
		return gerror.Cause(err)
	}

	// 更新时间小于已有的数据，不做更新
	if gtime.New(payload.LastUpdateAt).Sub(book.LastUpdateAt) < 0 && chapterLen <= book.ChapterNumber {
		return nil
	}

	isFinish, _ := service.Book().IsFinish(ctx, payload.LastUpdateAt)
	bookData := do.Book{
		LastChapterName:  lastChapter,
		LastUpdateAt:     gtime.New(payload.LastUpdateAt),
		ChapterNumber:    chapterLen,
		IsFinish:         isFinish,
		LastBookSourceId: payload.SourceId,
	}
	if payload.Cover != "" {
		bookData.Cover = payload.Cover
	}
	_, err = dao.Book.Ctx(ctx).Where("id = ?", payload.BookId).Update(bookData)
	if err != nil {
		return gerror.Cause(err)
	}
	_, err = service.Book().DetailWithCache(ctx, model.BookDetailInput{
		ID: int(payload.BookId),
	}, true)
	if err != nil {
		return gerror.Cause(err)
	}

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
