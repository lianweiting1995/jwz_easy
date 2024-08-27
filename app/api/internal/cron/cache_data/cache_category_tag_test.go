package cache_data_test

import (
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/const/job"
	"jwz_easy/app/api/internal/cron"
	"jwz_easy/app/api/internal/cron/cache_data"
	"testing"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
	_ "jwz_easy/app/api/internal/logic"
)

func TestCacheCategoryTagCron_Exec(t *testing.T) {
	ctx := context.Background()
	c := cache_data.NewICacheCategoryTagCron()
	c.SetParams(cron.CronParams{
		Name:    "cache_category_tag",
		JobType: job.JobTypeCacheCategoryTag,
		Params:  `{"sex": 2}`,
	})
	err := c.Exec(ctx)
	if err != nil {
		panic(err)
	}
}
