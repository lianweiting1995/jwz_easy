package cmd

import (
	"context"
	"jwz_easy/app/api/internal/register"
	"net/http"
	"net/url"
	"os"
	"strings"

	"github.com/gogf/gf/v2/os/gcache"
	"github.com/gogf/gf/v2/os/gcron"

	"jwz_easy/app/api/internal/composer/asynq"
	"jwz_easy/app/api/internal/helper"
	"jwz_easy/app/api/internal/service"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gcmd"
	"github.com/gogf/gf/v2/os/gproc"
	"jwz_easy/app/api/internal/composer/event"
	"jwz_easy/app/api/internal/composer/queue"
	"jwz_easy/app/api/internal/conf"
	global2 "jwz_easy/app/api/internal/global"
	"jwz_easy/app/api/internal/route"
	"jwz_easy/app/api/resource"
)

var (
	Main = gcmd.Command{
		Name:  "main",
		Usage: "main",
		Brief: "jwz_easy http server start",
		Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
			s := g.Server("")

			// 设置缓存
			redisCache := gcache.NewAdapterRedis(g.Redis())
			g.DB().GetCache().SetAdapter(redisCache)

			// API 路由
			route.ApiGroup(s)
			// 后台路由
			route.AdminGroup(s)

			// 添加静态文件访问
			staticFn := func(r *ghttp.Request) {
				staticServer := http.FileServer(http.FS(resource.Front))
				path := "front/build/" + strings.TrimLeft(r.Request.RequestURI, "/front")
				r.Request.URL = &url.URL{
					Path: path,
				}
				staticServer.ServeHTTP(r.Response.Writer, r.Request)
			}
			s.BindHandler("GET:/*", staticFn)

			// 初始化ID混淆器
			initIdConfuse(ctx)

			register.GofundInit(ctx)

			// 注册事件
			registerListener()

			// 队列任务
			go initQueueRun(ctx)
			go beginAsynqAdmin(ctx)

			// 定时任务
			go initCronRun(ctx)

			s.Run()
			return nil
		},
	}
)

// initQueueRun 初始化队列
func initQueueRun(ctx context.Context) {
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

// 开启队列后台
func beginAsynqAdmin(ctx context.Context) {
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

// initCronRun 定时任务执行
func initCronRun(ctx context.Context) {
	switchVal, err := g.Cfg().Get(ctx, "cron.switch")
	if err != nil {
		panic(err)
	}
	if !switchVal.Bool() {
		return
	}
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

	// Block listening the shutdown signal.
	g.Listen()
}

// 监听器注册
func registerListener() {
	global2.Event = &event.Event{}
	global2.Event.Init(conf.Listeners)
}

// 初始化ID混淆器
func initIdConfuse(ctx context.Context) {
	// 获取混淆ID的键值
	keyVar, err := g.Cfg().Get(ctx, "id_encode_key")
	if err != nil {
		panic(err)
	}
	key := keyVar.String()

	global2.IdConfuse = helper.NewIDConfuse([]byte(key))
}
