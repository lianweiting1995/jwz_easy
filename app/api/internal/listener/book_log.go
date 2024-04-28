package listener

import (
	"encoding/json"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/event"
	"jwz_easy/app/api/internal/model/do"
	"jwz_easy/app/api/internal/model/entity"
)

type BookLogListener struct {
}

func (b BookLogListener) Handle(ctx context.Context, e event.Event) error {
	var payload event.BookLogPayload
	err := json.Unmarshal(e.Payload, &payload)
	if err != nil {
		return err
	}
	var bookLog entity.BookLog
	err = dao.BookLog.Ctx(ctx).Where("book_id = ? and date = ? and hour = ? and source = ?", payload.BookId, payload.Date, payload.Hour, payload.FromAnalysis).Scan(&bookLog)
	if err != nil {
		return err
	}
	if bookLog.Id > 0 {
		_, err = dao.BookLog.Ctx(ctx).Where("id = ?", bookLog.Id).Increment("pv", 1)
	} else {
		_, err = dao.BookLog.Ctx(ctx).Data(do.BookLog{
			BookId: payload.BookId,
			Date:   payload.Date,
			Source: payload.FromAnalysis,
			Hour:   payload.Hour,
			Pv:     1,
		}).Insert()
	}

	return err
}

func (b BookLogListener) Listener() []event.EventType {
	return []event.EventType{
		event.BookLogEvent,
	}
}

func NewIBookLogListener() IListener {
	return BookLogListener{}
}
