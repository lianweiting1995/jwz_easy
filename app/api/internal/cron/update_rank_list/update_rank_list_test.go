package update_rank_list_test

import (
	"context"
	"jwz_easy/app/api/internal/const/job"
	"jwz_easy/app/api/internal/cron"
	"jwz_easy/app/api/internal/cron/update_rank_list"
	_ "jwz_easy/app/api/internal/logic"
	"testing"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
)

func TestNewIUpdateListCron(t *testing.T) {
	ctx := context.Background()
	c := update_rank_list.NewIUpdateRankListCron()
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
