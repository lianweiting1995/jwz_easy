package collect_book_source_test

import (
	"context"
	"encoding/json"
	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/hibiken/asynq"
	"jwz_easy/app/api/internal/job/collect_book_source"
	_ "jwz_easy/app/api/internal/logic"
	"sync"
	"testing"
)

func TestCollectBookSourceJob_Handle(t *testing.T) {
	job := collect_book_source.NewICollectBookSourceJob()
	// 起始采集点 2681
	ch := make(chan int, 20)
	wg := sync.WaitGroup{}
	for i := 3681; i < 4681; i++ {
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

}
