package cmd

import (
	"context"
	"github.com/sea-team/gofound/core"
	"jwz_easy/app/api/internal/composer/queue"
	"jwz_easy/app/api/internal/conf"
	"jwz_easy/app/api/internal/route"
	"os"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcmd"
	"github.com/gogf/gf/v2/os/gcron"
	"github.com/gogf/gf/v2/os/gproc"
)

var (
	Main = gcmd.Command{
		Name:  "main",
		Usage: "main",
		Brief: "jwz_easy http server start",
		Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
			s := g.Server("")
			// API 路由
			route.ApiGroup(s)
			// 后台路由
			route.AdminGroup(s)

			go func() {
				// 队列任务
				q := queue.NewQueue()
				if err = q.Init(ctx, conf.Jobs); err != nil {
					panic(err)
				}
			}()

			// 定时任务
			go cronRun(ctx)

			// 开启检索
			go func() {
				core.Initialize()
			}()

			s.Run()
			return nil
		},
	}
)

// cronRun 定时任务执行
func cronRun(ctx context.Context) {
	g.Log().Info(ctx, `cron job start`)

	for _, handleStruct := range conf.Crons {
		_, err := gcron.AddSingleton(ctx, handleStruct.RunTime, handleStruct.Cron.Handle)
		if err != nil {
			panic(err)
		}
	}
	// Register shutdown handler.
	gproc.AddSigHandlerShutdown(func(sig os.Signal) {
		g.Log().Info(ctx, `cron job shutdown`)
	})

	// Block listening the shutdown signal.
	g.Listen()
}
