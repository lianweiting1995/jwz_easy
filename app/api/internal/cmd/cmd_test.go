package cmd_test

import (
	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/composer/queue"
	"jwz_easy/app/api/internal/conf"
	_ "jwz_easy/app/api/internal/logic"
	"testing"
)

func TestAsynq(t *testing.T) {
	ctx := context.TODO()

	// 队列任务
	q := queue.NewQueue()
	if err := q.Init(ctx, conf.Jobs); err != nil {
		panic(err)
	}
}
