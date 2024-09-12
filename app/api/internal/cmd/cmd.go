package cmd

import (
	"context"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcache"
	"github.com/gogf/gf/v2/os/gcmd"
	"jwz_easy/app/api/internal/composer/event"
	"jwz_easy/app/api/internal/conf"
	global2 "jwz_easy/app/api/internal/global"
	"jwz_easy/app/api/internal/helper"
	"jwz_easy/app/api/internal/register"
	"jwz_easy/app/api/internal/route"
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

			// 初始化ID混淆器
			initIdConfuse(ctx)

			register.GofundInit(ctx)

			// 注册事件
			registerListener()

			// 队列任务
			go register.InitQueueRun(ctx)
			//go register.BeginAsynqAdmin(ctx)

			// 定时任务
			go register.InitCronRun(ctx)

			// 注册清理日志
			go register.InitCleanLog(ctx)

			// 注册定时采集统计任务
			go register.InitCollectAnalysisSave(ctx)

			s.Run()

			return nil
		},
	}
)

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
