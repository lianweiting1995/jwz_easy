package collect_book_test

import (
	"context"
	"jwz_easy/app/api/internal/const/job"
	"jwz_easy/app/api/internal/cron"
	"testing"

	"jwz_easy/app/api/internal/cron/collect_book"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
	_ "jwz_easy/app/api/internal/logic"
)

func TestCollectBookCron_Handle(t *testing.T) {
	// 1587709
	ctx := context.Background()
	c := collect_book.NewICollectBookCron()
	c.SetParams(cron.CronParams{
		Name:    "collect_book_source",
		JobType: job.JobTypeCollectSource,
		Params:  `{"start_index": 1450450, "end_index": 1460450}`,
	})
	err := c.Exec(ctx)
	if err != nil {
		panic(err)
	}
}
