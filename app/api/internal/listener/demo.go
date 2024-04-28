package listener

import (
	"fmt"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/event"
)

type DemoListener struct {
}

func (d DemoListener) Handle(ctx context.Context, e event.Event) error {
	fmt.Println("demo")
	return nil
}

func (d DemoListener) Listener() []event.EventType {
	return []event.EventType{
		event.DemoEvent,
	}
}

func NewDemo() IListener {
	return DemoListener{}
}
