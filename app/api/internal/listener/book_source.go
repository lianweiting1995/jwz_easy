package listener

import (
	"encoding/json"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/event"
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

	err = service.BookSource().UpdateWithId(ctx, model.BookSourceUpdateWithIdInput{
		Id:            payload.SourceId,
		Content:       payload.Content,
		LastCollectAt: payload.Date,
	})
	if err != nil {
		return gerror.Cause(err)
	}

	_, err = dao.Book.Ctx(ctx).Where("id = ?", payload.BookId).Update(do.Book{
		LastChapterName: payload.LastChapter,
		LastUpdateAt:    gtime.New(payload.Date),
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
