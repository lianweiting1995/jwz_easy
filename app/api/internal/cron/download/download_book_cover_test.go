package download_book_test

import (
	"context"
	"jwz_easy/app/api/internal/const/job"
	"jwz_easy/app/api/internal/cron"
	"jwz_easy/app/api/internal/cron/download"
	"testing"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
	_ "jwz_easy/app/api/internal/logic/collect_web"
)

func TestNewIDownloadBookCover(t *testing.T) {
	ctx := context.Background()
	c := download_book.NewIDownloadBookCoverCron()
	c.SetParams(cron.CronParams{
		Name:    "download_book_cover",
		JobType: job.JobTypeBookCoverDownload,
		Params:  `{"start_id": 1098422, "end_id": 1098422}`,
	})
	err := c.Exec(ctx)
	if err != nil {
		panic(err)
	}
}
