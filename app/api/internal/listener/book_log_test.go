package listener_test

import (
	"encoding/json"
	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/const/book_log"
	event2 "jwz_easy/app/api/internal/event"
	"jwz_easy/app/api/internal/listener"
	"strings"
	"testing"
	"time"
)

func TestNewIBookLogListener_Handler(t *testing.T) {
	l := listener.NewIBookLogListener()
	// 添加监听事件
	t1 := time.Now().Format(time.TimeOnly)
	tArr := strings.Split(t1, ":")
	p := event2.BookLogPayload{
		BookId:       5,
		Date:         time.Now().Format(time.DateOnly),
		FromAnalysis: book_log.SourceLocal,
		Hour:         tArr[0],
	}
	data, _ := json.Marshal(p)
	err := l.Handle(context.TODO(), event2.Event{
		Name:    event2.BookLogEvent,
		Payload: data,
	})
	if err != nil {
		panic(err)
	}
}
