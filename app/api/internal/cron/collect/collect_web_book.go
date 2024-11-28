package collect

import (
	"encoding/json"
	"fmt"
	"github.com/gogf/gf/v2/errors/gerror"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/composer/queue"
	"jwz_easy/app/api/internal/cron"
	"jwz_easy/app/api/internal/job/collect_web_book"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/entity"
	"jwz_easy/app/api/internal/service"
	"reflect"
	"sync"
	"sync/atomic"
	"time"
)

// 采集指定站点数据
type collectWebBookCron struct {
	cron.CronParams
}

func (c *collectWebBookCron) Exec(ctx context.Context) (err error) {
	var data model.CollectWebBookCron
	err = json.Unmarshal([]byte(c.Params), &data)
	if err != nil {
		return
	}
	if data.StartIndex >= data.EndIndex {
		return gerror.New("start egt end")
	}
	var collectWeb entity.CollectWeb
	err = service.CollectWeb().FirstCache(ctx, data.CollectWebId, &collectWeb)
	if err != nil {
		return
	}
	if reflect.ValueOf(collectWeb).IsZero() {
		err = gerror.Newf("collect web [%d] is empty", data.CollectWebId)
		return
	}

	q := queue.NewQueue()
	var index int64 = 0
	ch := make(chan int, 300)
	wg := sync.WaitGroup{}
	for i := data.StartIndex; i < data.EndIndex; i++ {
		ch <- 1
		wg.Add(1)
		go func(data model.CollectWebBookCron) {
			defer func() {
				<-ch
				wg.Done()
			}()
			payload := collect_web_book.CollectWebBookPayload{
				CollectWebId: data.CollectWebId,
				CollectType:  data.CollectWebType,
			}
			if data.CollectWebType == model.CollectSeparation {
				payload.DescUrl = fmt.Sprintf(data.DescUrl, i)
				payload.ChapterUrl = fmt.Sprintf(data.ChapterUrl, i)
			} else {
				payload.Url = fmt.Sprintf(data.TemplateUrl, i)
			}

			number := atomic.AddInt64(&index, 1)
			err = q.SendDelayJob(context.Background(),
				collect_web_book.CollectWebBookJobName,
				payload,
				time.Duration(number)*time.Second)
			if err != nil {
				return
			}
		}(data)
	}
	wg.Wait()

	return
}

func NewICollectWebBookCron() cron.IHandle {
	return &collectWebBookCron{}
}
