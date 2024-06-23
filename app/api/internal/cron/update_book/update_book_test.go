package update_book_test

import (
	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/cron/update_book"
	_ "jwz_easy/app/api/internal/logic"
	"testing"
)

func TestNewIUpdateBookCron(t *testing.T) {
	ctx := context.TODO()
	cron := update_book.NewIUpdateBookCron()
	cron.Handle(ctx)
}
