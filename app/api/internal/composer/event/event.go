package event

import (
	"encoding/json"
	"github.com/gogf/gf/v2/frame/g"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/err"
	e1 "jwz_easy/app/api/internal/event"
	"jwz_easy/app/api/internal/listener"
)

type Event struct {
}

var listenerMap = map[e1.EventType][]listener.IListener{}

func (e *Event) Init(listeners []listener.IListener) {
	for _, val := range listeners {
		for _, eVal := range val.Listener() {
			listenerMap[eVal] = append(listenerMap[eVal], val)
		}
	}
}

// Process 异步调用执行
func (e *Event) Process(ctx context.Context, event e1.EventType, payload any) error {
	if _, ok := listenerMap[event]; !ok {
		return err.EventNotFoundErr
	}
	if len(listenerMap[event]) == 0 {
		return err.EventNotFoundErr
	}
	for _, listenerVal := range listenerMap[event] {
		go func() {
			data, e := json.Marshal(payload)
			if e != nil {
				g.Log().Errorf(ctx, "Format event data failed")
				return
			}
			e = listenerVal.Handle(ctx, e1.Event{
				Name:    event,
				Payload: data,
			})
			if e != nil {
				g.Log().Errorf(ctx, "Event Handle failed! %+v", e)
			}
		}()
	}

	return nil
}
