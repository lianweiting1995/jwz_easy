package collect_web_book_test

import (
	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/const/job"
	"jwz_easy/app/api/internal/cron"
	"jwz_easy/app/api/internal/cron/collect_web_book"
	_ "jwz_easy/app/api/internal/logic"
	"testing"
)

func TestNewICollectWebBookCron(t *testing.T) {
	ctx := context.Background()
	c := collect_web_book.NewICollectWebBookCron()
	c.SetParams(cron.CronParams{
		Name:    "collect_web_book",
		JobType: job.JobTypeCollectWebBook,
		Params:  `{"collect_web_id": 72, "start_index": 10000, "end_index": 151000, "template_url": "https://www.qishuta.org/du/1/%d/"}`,
	})
	err := c.Exec(ctx)
	if err != nil {
		panic(err)
	}
}
