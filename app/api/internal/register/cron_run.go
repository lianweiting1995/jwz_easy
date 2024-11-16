package register

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcron"
	"github.com/gogf/gf/v2/os/gproc"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/conf"
	"jwz_easy/app/api/internal/service"
	"os"
)

func InitCronRun(ctx context.Context) {
	switchVal, err := g.Cfg().Get(ctx, "cron.switch")
	if err != nil {
		panic(err)
	}
	if switchVal.Bool() {
		g.Log().Info(ctx, `cron job start`)

		jobOutput, err := service.Job().GetJobsWithCache(ctx)
		if err != nil {
			panic(err)
		}

		for _, job := range jobOutput.Jobs {
			c := conf.Cron(job.Type).SetName(job.Name).SetParams(job.Params)

			_, err := gcron.AddSingleton(ctx, job.Runtime, c.Handle, job.Name)
			if err != nil {
				panic(err)
			}
		}

		// Create shutdown handler.
		gproc.AddSigHandlerShutdown(func(sig os.Signal) {
			g.Log().Info(ctx, `cron job shutdown`)
		})
	}

	// Block listening the shutdown signal.
	g.Listen()
}
