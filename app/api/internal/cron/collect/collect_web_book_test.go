package collect_test

import (
	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/const/job"
	"jwz_easy/app/api/internal/cron"
	"jwz_easy/app/api/internal/cron/collect"
	_ "jwz_easy/app/api/internal/logic"
	"testing"
)

func TestNewICollectWebBookCron(t *testing.T) {
	ctx := context.Background()
	c := collect.NewICollectWebBookCron()
	c.SetParams(cron.CronParams{
		Name:    "collect_web_book",
		JobType: job.JobTypeCollectWebBook,
		Params: `{
    "desc_url": "https://xszj.org/b/%d/",
    "end_index": 1961,
    "chapter_url": "https://xszj.org/b/%d/cs/1",
    "start_index": 1960,
    "template_url": "",
    "collect_web_id": 89,
    "collect_web_type": 0
}`,
	})
	err := c.Exec(ctx)
	if err != nil {
		panic(err)
	}
}
