package listener

import (
	"encoding/json"
	"github.com/gogf/gf/v2/errors/gerror"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/event"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"
	"net/url"
	"time"
)

type RequestCollectWebListener struct {
}

func (r RequestCollectWebListener) Handle(ctx context.Context, e event.Event) error {
	var payload event.RequestCollectWebPayload
	err := json.Unmarshal(e.Payload, &payload)
	if err != nil {
		return gerror.Cause(err)
	}

	urlParse, err := url.Parse(payload.Url)
	if err != nil {
		return gerror.Cause(err)
	}
	domain := urlParse.Hostname()

	err = service.CollectWebAnalysis().AnalysisRequestResultWithCache(ctx, model.AnalysisRequestResultInput{
		Date:   time.Now().Format(time.DateOnly),
		Domain: domain,
		Code:   payload.Code,
		Failed: payload.FailedMessage,
	})

	return gerror.Cause(err)
}

func (r RequestCollectWebListener) Listener() []event.EventType {
	return []event.EventType{
		event.RequestCollectWebEvent,
	}
}

func NewIRequestCollectWebListener() IListener {
	return RequestCollectWebListener{}
}
