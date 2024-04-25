package event

const DemoEvent EventType = "demo_event"

type DemoPayload struct {
	Name string
}
