package collect_web_book_test

import (
	"encoding/json"
	"fmt"
	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/hibiken/asynq"
	global2 "github.com/sea-team/gofound/global"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/composer/event"
	"jwz_easy/app/api/internal/composer/gofund"
	"jwz_easy/app/api/internal/conf"
	"jwz_easy/app/api/internal/global"
	"jwz_easy/app/api/internal/job/collect_web_book"
	_ "jwz_easy/app/api/internal/logic"
	_ "jwz_easy/app/api/internal/packed"
	"sync"
	"testing"
	"time"

	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
)

func init() {
	ctx := context.Background()
	global.Event = &event.Event{}
	global.Event.Init(conf.Listeners)

	cfg, _ := g.Cfg().Get(ctx, "gofund")
	var goFundCfg global2.Config
	_ = cfg.Scan(&goFundCfg)
	goFundCfg.EnableAdmin = false
	goFund := gofund.NewGoFund()
	goFund.Init(ctx, goFundCfg)
	global.ComposerGoFund = goFund
	time.Sleep(2 * time.Second)
}

func TestCollectWebBookJob_Handle(t *testing.T) {
	collectWebId := 72
	wg := sync.WaitGroup{}
	ctx := context.Background()

	for i := 127574; i < 127575; i++ {
		wg.Add(1)
		go func(i int, wg *sync.WaitGroup) {
			defer func() {
				wg.Done()
			}()
			g.Log().Infof(ctx, "[start] index.%d start", i)
			payload := collect_web_book.CollectWebBookPayload{
				CollectWebId: collectWebId,
				Url:          fmt.Sprintf("https://www.qishuta.org/du/1/%d/", i),
				//Url: "https://www.shuhaiju.net/80_80678/",
			}
			data, _ := json.Marshal(payload)

			task := asynq.NewTask(collect_web_book.CollectWebBookJobName, data)
			ctx := context.Background()
			err := collect_web_book.NewICollectWebBookJob().Handle(ctx, task)
			if err != nil {
				g.Log().Infof(ctx, "[error] index.%d collect failed!! %+v", i, err)
			}
		}(i, &wg)
	}
	wg.Wait()

	fmt.Printf("wait gofund insert\n")
	time.Sleep(7 * time.Second)
}
