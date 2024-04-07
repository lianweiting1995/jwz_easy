package cmd

import (
	"context"
	"jwz_easy/app/api/internal/composer/queue"
	"jwz_easy/app/api/internal/job"
	"os"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gcmd"
	"github.com/gogf/gf/v2/os/gcron"
	"github.com/gogf/gf/v2/os/gproc"

	"jwz_easy/app/api/internal/controller/book"
	"jwz_easy/app/api/internal/cron"
)

var (
	Main = gcmd.Command{
		Name:  "main",
		Usage: "main",
		Brief: "jwz_easy http server start",
		Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
			s := g.Server("")
			s.Group("/", func(group *ghttp.RouterGroup) {
				group.Middleware(ghttp.MiddlewareHandlerResponse)
				group.Bind(book.NewV1())
			})

			go func() {
				// 队列任务
				q := queue.NewQueue()
				if err = q.Init(ctx, job.Jobs); err != nil {
					panic(err)
				}
			}()

			// 定时任务
			go cronRun(ctx)

			s.Run()
			return nil
		},
	}
)

// cronRun 定时任务执行
func cronRun(ctx context.Context) {
	g.Log().Info(ctx, `cron job start`)

	for _, handleStruct := range cron.Crons {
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
