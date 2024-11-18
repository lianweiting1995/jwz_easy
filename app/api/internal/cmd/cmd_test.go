package cmd_test

import (
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/composer/queue"
	"jwz_easy/app/api/internal/conf"
	"testing"
	"time"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
	_ "jwz_easy/app/api/internal/logic"
)

func TestAsynq(t *testing.T) {
	ctx := context.TODO()

	// 队列任务
	q := queue.NewQueue()
	if err := q.Init(ctx, conf.Jobs); err != nil {
		panic(err)
	}

	time.Sleep(10 * time.Second)
}

func TestCron(t *testing.T) {
	job := struct {
		Type   int
		Name   string
		Params string
	}{
		Type:   9,
		Name:   "cache_tag_book_boy",
		Params: `{"sex": 1}`,
	}

	c := conf.Cron(job.Type).SetName(job.Name).SetParams(job.Params)

	c.Handle(context.Background())
}
