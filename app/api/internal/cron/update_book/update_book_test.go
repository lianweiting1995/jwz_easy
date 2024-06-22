package update_book_test

import (
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/cron/update_book"
	"testing"
)

func TestNewIUpdateBookCron(t *testing.T) {
	ctx := context.TODO()
	cron := update_book.NewIUpdateBookCron()
	cron.Handle(ctx)
}
