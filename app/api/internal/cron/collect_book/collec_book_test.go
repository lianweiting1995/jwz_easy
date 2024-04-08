package collect_book_test

import (
	"context"
	"testing"

	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
)

func TestCollectBookCron_Handle(t *testing.T) {
	c := NewICollectBookCron()
	c.Handle(context.TODO())
}
