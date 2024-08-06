package collect_web_book_test

import (
	"encoding/json"
	"fmt"
	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/hibiken/asynq"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/composer/event"
	"jwz_easy/app/api/internal/conf"
	"jwz_easy/app/api/internal/global"
	"jwz_easy/app/api/internal/job/collect_web_book"
	_ "jwz_easy/app/api/internal/logic"
	"jwz_easy/app/api/internal/register"
	"sync"
	"testing"
	"time"

	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
)

func TestCollectWebBookJob_Handle(t *testing.T) {
	ctx := context.TODO()

	global.Event = &event.Event{}
	global.Event.Init(conf.Listeners)
	register.GofundInit(ctx)
	time.Sleep(9 * time.Second)

	collectWebId := 72
	wg := sync.WaitGroup{}

	for i := 152513; i < 152514; i++ {
		wg.Add(1)
		go func(i int, wg *sync.WaitGroup) {
			defer func() {
				wg.Done()
			}()
			g.Log().Infof(ctx, "[start] index.%d start", i)
			payload := collect_web_book.CollectWebBookPayload{
				CollectWebId: collectWebId,
				Url:          fmt.Sprintf("https://www.qishuta.org/du/1/%d/", i),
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
