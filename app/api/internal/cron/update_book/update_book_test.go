package update_book_test

import (
	"jwz_easy/app/api/internal/const/job"
	update_book2 "jwz_easy/app/api/internal/job/update_book"
	"testing"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
	"golang.org/x/net/context"

	cron2 "jwz_easy/app/api/internal/cron"

	"jwz_easy/app/api/internal/cron/update_book"
)

func TestNewIUpdateBookCron(t *testing.T) {
	ctx := context.Background()
	cron := update_book.NewIUpdateBookCron()
	cron.SetParams(cron2.CronParams{
		Name:    update_book2.UpdateBookJobName,
		Params:  `{"start_id": 1000000, "end_id": 1089651}`,
		JobType: job.JobTypeBookUpdate,
	})
	err := cron.Exec(ctx)
	if err != nil {
		panic(err)
	}
}
