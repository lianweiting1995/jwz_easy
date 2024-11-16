package event_test

import (
	"jwz_easy/app/api/internal/composer/event"
	event2 "jwz_easy/app/api/internal/event"
	"testing"
	"time"
)

func TestDemoEvent(t *testing.T) {
	e := event.Event{}
	err := e.Process(event2.DemoEvent, event2.DemoPayload{}, false)
	if err != nil {
		panic(err)
	}
	err = e.Process(event2.DemoEvent, event2.DemoPayload{}, false)
	if err != nil {
		panic(err)
	}
	time.Sleep(2 * time.Second)
}
