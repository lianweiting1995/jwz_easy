package event

import (
	"encoding/json"
	"errors"
	"github.com/gogf/gf/v2/frame/g"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/err"
	e1 "jwz_easy/app/api/internal/event"
	"jwz_easy/app/api/internal/listener"
)

type Event struct {
}

func NewEvent() *Event {
	return &Event{}
}

var listenerMap map[e1.EventType][]listener.IListener

func (e *Event) Init(listeners []listener.IListener) {
	listenerMap = map[e1.EventType][]listener.IListener{}

	for _, val := range listeners {
		for _, eVal := range val.Listener() {
			listenerMap[eVal] = append(listenerMap[eVal], val)
		}
	}
}

// Process 异步调用执行 async 是否同步执行
func (e *Event) Process(event e1.EventType, payload any, async bool) error {
	// 监听映射
	if listenerMap == nil {
		e.Init(listener.Listeners)
	}

	ctx := context.Background()
	if _, ok := listenerMap[event]; !ok {
		return err.EventNotFoundErr
	}
	if len(listenerMap[event]) == 0 {
		return err.EventNotFoundErr
	}

	handleFn := func(listenerVal listener.IListener) error {
		data, e := json.Marshal(payload)
		if e != nil {
			return errors.New("format event data failed")
		}
		e = listenerVal.Handle(ctx, e1.Event{
			Name:    event,
			Payload: data,
		})
		if e != nil {
			return e
		}

		return nil
	}

	for _, listenerVal := range listenerMap[event] {
		if async {
			e := handleFn(listenerVal)
			if e != nil {
				return e
			}
		} else {
			go func(listenerVal listener.IListener) {
				defer func() {
					e := recover()
					if e != nil {
						g.Log().Errorf(ctx, "event [%s][%+v] exec panic!! %+v", event, payload, e)
					}
				}()
				e := handleFn(listenerVal)
				if e != nil {
					g.Log().Errorf(ctx, "event [%s][%+v] exec failed!! %+v", event, payload, e)
				}
			}(listenerVal)
		}
	}

	return nil
}
