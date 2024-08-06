package download_book_cover_test

import (
	"context"
	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
	"jwz_easy/app/api/internal/composer/event"
	"jwz_easy/app/api/internal/conf"
	"jwz_easy/app/api/internal/const/job"
	"jwz_easy/app/api/internal/cron"
	"jwz_easy/app/api/internal/cron/download_book_cover"
	"jwz_easy/app/api/internal/global"
	_ "jwz_easy/app/api/internal/logic/collect_web"
	"testing"
)

func init() {
	global.Event = &event.Event{}
	global.Event.Init(conf.Listeners)
}

func TestNewIDownloadBookCover(t *testing.T) {
	ctx := context.Background()
	c := download_book_cover.NewIDownloadBookCoverCron()
	c.SetParams(cron.CronParams{
		Name:    "download_book_cover",
		JobType: job.JobTypeBookCoverDownload,
		Params:  `{"start_id": 1000000, "end_id": 1089651}`,
	})
	err := c.Exec(ctx)
	if err != nil {
		panic(err)
	}
}
