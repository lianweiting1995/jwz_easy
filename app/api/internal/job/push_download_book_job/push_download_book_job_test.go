package push_download_book_job_test

import (
	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
	"github.com/hibiken/asynq"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/job/push_download_book_job"
	_ "jwz_easy/app/api/internal/logic"
	"testing"
)

func TestPushDownloadBookJobJob_Handle(t *testing.T) {
	ctx := context.Background()
	data := []byte(`{"book_id": 10086}`)
	task := asynq.NewTask(push_download_book_job.PushDownloadBookJobName, data)
	j := push_download_book_job.NewIPushDownloadBookJobJob()
	err := j.Handle(ctx, task)
	if err != nil {
		panic(err)
	}
}
