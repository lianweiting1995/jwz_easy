package collect_test

import (
	"context"
	"jwz_easy/app/api/internal/cron/collect"
	"testing"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
)

func TestCollectCategoryCron_Handle(t *testing.T) {
	c := collect.NewICollectCategoryCron()
	c.Exec(context.TODO())
}
