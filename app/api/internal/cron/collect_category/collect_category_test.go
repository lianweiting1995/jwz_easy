package collect_category_test

import (
	"context"
	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	"jwz_easy/app/api/internal/cron/collect_category"
	"testing"
)

func TestCollectCategoryCron_Handle(t *testing.T) {
	c := collect_category.NewICollectCategoryCron()
	c.Handle(context.TODO())
}
