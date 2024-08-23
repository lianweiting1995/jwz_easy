package push_download_book_job_test

import (
	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/composer/event"
	"jwz_easy/app/api/internal/conf"
	"jwz_easy/app/api/internal/global"
	"jwz_easy/app/api/internal/job/push_download_book_job"
	_ "jwz_easy/app/api/internal/logic"
	"testing"
	"time"
)

func TestPushDownloadBookJobJob_Handle(t *testing.T) {
	ctx := context.Background()
	global.Event = &event.Event{}
	global.Event.Init(conf.Listeners)
	data := []byte(`{"book_id": 1098425}`)
	j := push_download_book_job.NewIPushDownloadBookJobJob()
	err := j.Exec(ctx, data)
	if err != nil {
		panic(err)
	}
	time.Sleep(3 * time.Second)
}
