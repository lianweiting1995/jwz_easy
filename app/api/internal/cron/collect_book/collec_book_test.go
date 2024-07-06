package collect_book_test

import (
	"context"
	"testing"

	"jwz_easy/app/api/internal/cron/collect_book"

	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
)

func TestCollectBookCron_Handle(t *testing.T) {
	c := collect_book.NewICollectBookCron()
	c.Exec(context.TODO())
}
