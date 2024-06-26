package cmd_test

import (
	"fmt"
	"jwz_easy/app/api/internal/composer/queue"
	"jwz_easy/app/api/internal/conf"
	_ "jwz_easy/app/api/internal/logic"
	"testing"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
	"golang.org/x/net/context"
)

func TestAsynq(t *testing.T) {

	fmt.Println("xxxx")
	return

	ctx := context.TODO()

	// 队列任务
	q := queue.NewQueue()
	if err := q.Init(ctx, conf.Jobs); err != nil {
		panic(err)
	}
}
