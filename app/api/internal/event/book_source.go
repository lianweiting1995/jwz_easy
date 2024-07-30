package event

import "time"

const BookSourceEvent EventType = "book_source"

type BookSourcePayload struct {
	SourceId    int
	Content     []byte
	Date        time.Time
	LastChapter string
	BookId      uint
}
