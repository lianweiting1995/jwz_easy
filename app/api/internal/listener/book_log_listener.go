package listener

import (
	"fmt"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/event"
)

type BookLogListener struct {
}

func (b BookLogListener) Handle(ctx context.Context, e event.Event) error {
	fmt.Println("book_log")
	return nil
}

func (b BookLogListener) Listener() []event.EventType {
	return []event.EventType{
		event.BookLogEvent,
	}
}

func NewIBookLogListener() IListener {
	return BookLogListener{}
}
