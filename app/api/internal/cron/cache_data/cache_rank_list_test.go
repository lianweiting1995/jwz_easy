package cache_data_test

import (
	"context"
	"jwz_easy/app/api/internal/const/job"
	"jwz_easy/app/api/internal/cron"
	"jwz_easy/app/api/internal/cron/cache_data"
	"testing"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
	_ "jwz_easy/app/api/internal/logic"
)

func TestNewIUpdateListCron(t *testing.T) {
	ctx := context.Background()
	c := cache_data.NewIUpdateRankListCron()
	c.SetParams(cron.CronParams{
		Name:    "update_rank_list",
		JobType: job.JobTypeUpdateRankList,
		Params:  `{"items": ["new", "recommend", "update", "finish"]}`,
	})
	err := c.Exec(ctx)
	if err != nil {
		panic(err)
	}
}
