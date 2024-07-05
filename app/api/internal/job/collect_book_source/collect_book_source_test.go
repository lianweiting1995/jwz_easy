package collect_book_source_test

import (
	"context"
	"encoding/json"
	"jwz_easy/app/api/internal/composer/event"
	"jwz_easy/app/api/internal/conf"
	"sync"
	"testing"
	"time"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/hibiken/asynq"
	"github.com/sea-team/gofound/global"

	"jwz_easy/app/api/internal/composer/gofund"
	global2 "jwz_easy/app/api/internal/global"
	"jwz_easy/app/api/internal/job/collect_book_source"
	_ "jwz_easy/app/api/internal/logic"
)

func TestCollectBookSourceJob_Handle(t *testing.T) {
	global2.Event = &event.Event{}
	global2.Event.Init(conf.Listeners)
	err := initGoFund(context.TODO())
	if err != nil {
		panic(err)
	}
	job := collect_book_source.NewICollectBookSourceJob()
	// 起始采集点 2681
	ch := make(chan int, 20)
	wg := sync.WaitGroup{}
	start := 591594
	for i := start; i < start+200; i++ {
		ch <- 1
		wg.Add(1)
		go func() {
			defer func() {
				wg.Done()
				<-ch
			}()
			payload := collect_book_source.CollectBookSourcePayload{
				CollectSourceId: uint(i),
			}
			taskData, _ := json.Marshal(payload)
			taskParams := asynq.NewTask(collect_book_source.CollectBookSourceName, taskData)
			err := job.Handle(context.TODO(), taskParams)
			if err != nil {
				g.Log().Errorf(context.TODO(), "%+v", err)
			} else {
				g.Log().Infof(context.TODO(), "collect [%d] end", i)
			}
		}()
	}
	wg.Wait()

	g.Log().Info(context.TODO(), "等待数据录入 goFund")
	time.Sleep(10 * time.Second)
	g.Log().Info(context.TODO(), "结束")
}

func initGoFund(ctx context.Context) error {
	g.Log().Info(ctx, "init go fund composer")

	cfg, err := g.Cfg().Get(ctx, "gofund")

	var goFundCfg global.Config
	if err == nil {
		err = cfg.Scan(&goFundCfg)
	}
	if err != nil {
		return err
	}

	goFund := gofund.NewGoFund()
	goFund.Init(ctx, goFundCfg)

	var dbs []string
	cfg2, err := g.Cfg().Get(ctx, "gofund.db")
	if err == nil {
		err = cfg2.Scan(&dbs)
	}
	if err != nil {
		panic(err)
	}
	for _, dbVal := range dbs {
		if result := goFund.DBHas(ctx, dbVal); !result {
			goFund.DBCreate(ctx, dbVal)
		}
	}

	global2.ComposerGoFund = goFund

	g.Log().Info(ctx, "稍等片刻，初始化 goFund")
	time.Sleep(2 * time.Second)

	return nil
}
