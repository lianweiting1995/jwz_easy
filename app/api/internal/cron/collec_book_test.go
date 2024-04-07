package cron_test

import (
	"context"
	"testing"

	_ "github.com/gogf/gf/contrib/nosql/redis/v2"

	"jwz_easy/app/api/internal/cron"
)

func TestCollectBookCron_Handle(t *testing.T) {
	c := cron.NewICollectBookCron()
	c.Handle(context.TODO())
}
