package register

import (
	"github.com/gogf/gf/v2/frame/g"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/composer/asynq"
	"jwz_easy/app/api/internal/composer/queue"
	"jwz_easy/app/api/internal/conf"
)

// InitQueueRun 初始化队列
func InitQueueRun(ctx context.Context) {
	switchVal, err := g.Cfg().Get(ctx, "asynq.switch")
	if err != nil {
		panic(err)
	}
	if !switchVal.Bool() {
		return
	}
	g.Log().Info(ctx, `queue start`)
	// 队列任务
	q := queue.NewQueue()
	if err = q.Init(ctx, conf.Jobs); err != nil {
		panic(err)
	}

}

// BeginAsynqAdmin 开启队列后台
func BeginAsynqAdmin(ctx context.Context) {
	gVar, err := g.Cfg().Get(ctx, "asynq.admin")
	cfg := asynq.Config{}
	if err == nil {
		err = gVar.Scan(&cfg)
	}
	if err == nil {
		err = asynq.AdminServer(ctx, &cfg)
	}
	if err != nil {
		panic(err)
	}
}
