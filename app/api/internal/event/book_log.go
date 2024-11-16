package event

const BookLogEvent EventType = "book_log_event"

type BookLogPayload struct {
	BookId       uint
	FromAnalysis uint // 统计来源
	Date         string
	Hour         string
}
