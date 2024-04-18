package collect_book_source_test

import (
	"context"
	"encoding/json"
	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	"github.com/hibiken/asynq"
	"jwz_easy/app/api/internal/job/collect_book_source"
	_ "jwz_easy/app/api/internal/logic"
	"testing"
)

func TestCollectBookSourceJob_Handle(t *testing.T) {
	job := collect_book_source.NewICollectBookSourceJob()
	payload := collect_book_source.CollectBookSourcePayload{
		CollectSourceId: 70004,
		BookId:          70,
	}
	taskData, _ := json.Marshal(payload)
	taskParams := asynq.NewTask(collect_book_source.CollectBookSourceName, taskData)
	err := job.Handle(context.TODO(), taskParams)
	if err != nil {
		panic(err)
	}
}
