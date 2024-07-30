package event_test

import (
	"jwz_easy/app/api/internal/composer/event"
	"jwz_easy/app/api/internal/conf"
	event2 "jwz_easy/app/api/internal/event"
	"testing"
	"time"
)

func TestDemoEvent(t *testing.T) {
	e := event.Event{}
	e.Init(conf.Listeners)
	err := e.Process(event2.DemoEvent, event2.DemoPayload{}, false)
	if err != nil {
		panic(err)
	}
	time.Sleep(2 * time.Second)
}
