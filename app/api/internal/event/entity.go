package event

// EventType 指定的事件类型
type EventType string

// Event 事件调用参数
type Event struct {
	Name    EventType // 事件名称
	Payload []byte    // 参数
}
