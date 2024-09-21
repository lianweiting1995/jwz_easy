package listener

import (
	"encoding/json"
	"github.com/gogf/gf/v2/errors/gerror"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/event"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"
	"time"
)

type CollectBookAnalysisListener struct {
}

func (c CollectBookAnalysisListener) Handle(ctx context.Context, e event.Event) error {
	var uri string
	switch e.Name {
	case event.BookSaveEvent:
		var payload event.BookSavePayload
		err := json.Unmarshal(e.Payload, &payload)
		if err != nil {
			return gerror.Cause(err)
		}
		uri = payload.Uri
	case event.BookSourceEvent:
		var payload event.BookSourcePayload
		err := json.Unmarshal(e.Payload, &payload)
		if err != nil {
			return gerror.Cause(err)
		}
		uri = payload.Uri
	}

	err := service.CollectBookAnalysis().AnalysisWithCache(ctx, model.CollectBookAnalysisInput{
		Date: time.Now().Format(time.DateOnly),
		Url:  uri,
	})

	return gerror.Cause(err)
}

func (c CollectBookAnalysisListener) Listener() []event.EventType {
	return []event.EventType{
		event.BookSourceEvent,
		event.BookSaveEvent,
	}
}

func NewICollectBookAnalysisListener() IListener {
	return CollectBookAnalysisListener{}
}
