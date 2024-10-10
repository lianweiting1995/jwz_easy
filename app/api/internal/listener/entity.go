package listener

import (
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/event"
)

type IListener interface {
	Handle(ctx context.Context, e event.Event) error
	Listener() []event.EventType
}

// Listeners 注册监听器
var Listeners = []IListener{
	NewDemo(),
	NewIBookLogListener(),
	NewIBookSourceListener(),
	//NewIGoFundCacheListener(),
	NewIRequestCollectWebListener(),
	NewICollectBookAnalysisListener(),
}
