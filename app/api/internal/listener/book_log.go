package listener

import (
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/gogf/gf/v2/errors/gerror"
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
		return gerror.Cause(err)
	}
	var bookLog entity.BookLog
	err = dao.BookLog.Ctx(ctx).Where("book_id = ?", payload.BookId).
		Where("date = ?", payload.Date).
		Where("hour = ?", payload.Hour).
		Where("source = ?", payload.FromAnalysis).
		Scan(&bookLog)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return gerror.Cause(err)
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

	return gerror.Cause(err)
}

func (b BookLogListener) Listener() []event.EventType {
	return []event.EventType{
		event.BookLogEvent,
	}
}

func NewIBookLogListener() IListener {
	return BookLogListener{}
}
