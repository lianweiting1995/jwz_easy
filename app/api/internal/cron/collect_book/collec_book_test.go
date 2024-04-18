package collect_book_test

import (
	"context"
	"jwz_easy/app/api/internal/cron/collect_book"
	"testing"

	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
)

func TestCollectBookCron_Handle(t *testing.T) {
	c := collect_book.NewICollectBookCron()
	c.Handle(context.TODO())
}
