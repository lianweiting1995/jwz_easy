package event

const BookLogEvent EventType = "book_log_event"

type BookLogPayload struct {
	Name1 string
}
