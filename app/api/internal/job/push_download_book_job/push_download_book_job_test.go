package push_download_book_job_test

import (
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/job/push_download_book_job"
	"testing"
	"time"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
	_ "jwz_easy/app/api/internal/logic"
)

func TestPushDownloadBookJobJob_Handle(t *testing.T) {
	ctx := context.Background()
	data := []byte(`{"book_id": 137493}`)
	j := push_download_book_job.NewIPushDownloadBookJobJob()
	err := j.Exec(ctx, data)
	if err != nil {
		panic(err)
	}
	time.Sleep(3 * time.Second)
}
