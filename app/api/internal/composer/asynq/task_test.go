package asynq_test

import (
	"fmt"
	"github.com/gogf/gf/v2/frame/g"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/composer/asynq"
	"testing"
)

func TestAsynqTask_PendingList(t *testing.T) {
	ctx := context.Background()
	gVar, _ := g.Cfg().Get(ctx, "asynq.admin")
	cfg := asynq.Config{}
	_ = gVar.Scan(&cfg)
	aq, _ := asynq.NewTask(&cfg)
	result, err := aq.PendingList(1, 20, "job:update_book")
	if err != nil {
		panic(err)
	}
	fmt.Println(result)
}
