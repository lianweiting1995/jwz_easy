package download_book_test

import (
	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/const/job"
	"jwz_easy/app/api/internal/cron"
	"jwz_easy/app/api/internal/cron/download_book"
	_ "jwz_easy/app/api/internal/logic"
	"jwz_easy/app/api/internal/model"
	"testing"
)

func TestDownloadBookCron_Exec(t *testing.T) {
	ctx := context.Background()

	data := model.DownloadBookCron{
		StartId: 218303,
		EndId:   218304,
	}
	bData, _ := data.String()

	c := download_book.NewIDownloadBookCron()
	c.SetParams(cron.CronParams{
		Name:    "download_book",
		JobType: job.JobTypeDownloadBook,
		Params:  bData,
	})
	err := c.Exec(ctx)
	if err != nil {
		panic(err)
	}
}
