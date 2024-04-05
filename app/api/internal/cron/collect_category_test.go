package cron_test

import (
	"context"
	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	"jwz_easy/app/api/internal/cron"
	"testing"
)

func TestCollectCategoryCron_Handle(t *testing.T) {
	c := cron.NewICollectCategoryCron()
	c.Handle(context.TODO())
}
