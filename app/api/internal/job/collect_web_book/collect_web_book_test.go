package collect_web_book_test

import (
	"encoding/json"
	"fmt"
	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
	"github.com/gogf/gf/v2/frame/g"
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

			ctx := context.Background()
			err := collect_web_book.NewICollectWebBookJob().Exec(ctx, data)
			if err != nil {
				g.Log().Infof(ctx, "[error] index.%d collect failed!! %+v", i, err)
			}
		}(i, &wg)
	}
	wg.Wait()

	fmt.Printf("wait gofund insert\n")
	time.Sleep(7 * time.Second)
}

func TestCollectWebBookJob_Exec(t *testing.T) {
	requestUri := "https://www.qushucheng.com/book_94996432/"
	collectWebId := 83
	ctx := context.TODO()

	global.Event = &event.Event{}
	global.Event.Init(conf.Listeners)
	register.GofundInit(ctx)
	payload := collect_web_book.CollectWebBookPayload{
		CollectWebId: collectWebId,
		Url:          requestUri,
	}
	data, _ := json.Marshal(payload)

	err := collect_web_book.NewICollectWebBookJob().Exec(ctx, data)

	if err != nil {
		panic(err)
	}
}
