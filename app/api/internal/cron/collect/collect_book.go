package collect

import (
	"context"
	"encoding/json"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"jwz_easy/app/api/internal/composer/queue"
	"jwz_easy/app/api/internal/cron"
	"jwz_easy/app/api/internal/job/collect_book_source"
	"jwz_easy/app/api/internal/model"
	"sync"
	"sync/atomic"
	"time"
)

// 采集书籍
type collectBookCron struct {
	cron.CronParams
}

func (c *collectBookCron) Exec(ctx context.Context) (err error) {
	var data model.CollectSourceBookCron
	err = json.Unmarshal([]byte(c.Params), &data)
	if err != nil {
		return
	}
	if data.StartIndex >= data.EndIndex {
		err = gerror.Newf("start [%d] egt [%d]", data.StartIndex, data.EndIndex)
		return
	}
	q := queue.NewQueue()
	var index int64 = 0
	wg := sync.WaitGroup{}
	ch := make(chan int, 60)

	for i := data.StartIndex; i < data.EndIndex; i++ {
		ch <- 1
		wg.Add(1)
		go func(i int) {
			defer func() {
				wg.Done()
				<-ch
			}()
			number := atomic.AddInt64(&index, 1)
			err = q.SendDelayJob(ctx, collect_book_source.CollectBookSourceName, collect_book_source.CollectBookSourcePayload{
				CollectSourceId: uint(i),
			}, time.Second*time.Duration(number))
			if err != nil {
				g.Log().Errorf(ctx, "send job [%d] failed!! %+v", i, err)
				return
			}
		}(i)
	}
	wg.Wait()

	return
}

// NewICollectBookCron 采集书籍任务，定时采集，检测任务是否异常没有执行
func NewICollectBookCron() cron.IHandle {
	return &collectBookCron{}
}
