package event

var BookSaveEvent EventType = "book_save_event"

type BookSavePayload struct {
	BookId int
	Uri    string
}
