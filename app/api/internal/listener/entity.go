package listener

import (
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/event"
)

type IListener interface {
	Handle(ctx context.Context, e event.Event) error
	Listener() []event.EventType
}
