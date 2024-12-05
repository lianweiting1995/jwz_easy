package collect_web_book_test

import (
	"encoding/json"
	"fmt"
	"jwz_easy/app/api/internal/job/collect_web_book"
	"jwz_easy/app/api/internal/register"
	"sync"
	"testing"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
	"golang.org/x/net/context"

	_ "jwz_easy/app/api/internal/logic"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
)

func TestCollectWebBookJob_Handle(t *testing.T) {
	ctx := context.TODO()

	register.GofundInit(ctx)
	collectWebId := 89
	wg := sync.WaitGroup{}
	ch := make(chan int, 1)

	for i := 2184; i < 2284; i++ {
		ch <- 1
		wg.Add(1)
		go func(i int, wg *sync.WaitGroup) {
			defer func() {
				wg.Done()
				<-ch
			}()
			g.Log().Infof(ctx, "[start] index.%d start", i)
			payload := collect_web_book.CollectWebBookPayload{
				CollectWebId: collectWebId,
				//Url:          fmt.Sprintf("https://www.qishuta.org/du/1/%d/", i),
				DescUrl:    fmt.Sprintf("https://xszj.org/b/%d/", i),
				ChapterUrl: fmt.Sprintf("https://xszj.org/b/%d/cs/1", i),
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
}

func TestCollectWebBookJob_Handle2(t *testing.T) {
	//data := `{"collect_web_id":72,"url":"http://www.xqishuta.net/du/1/32/","last_page_index":0}`
	data := `{"collect_web_id":89,"url":"","last_page_index":0,"collect_type":2,"desc_url":"https://xszj.org/b/15499/","chapter_url":"https://xszj.org/b/15499/cs/1"}`
	err := collect_web_book.NewICollectWebBookJob().Exec(gctx.GetInitCtx(), []byte(data))
	if err != nil {
		panic(err)
	}
}

func TestCollectWebBookJob_Exec(t *testing.T) {
	requestUri := "https://www.shuhaiju.net/73_73347/"
	collectWebId := 9
	ctx := context.TODO()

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
	time.Sleep(3 * time.Second)
}
