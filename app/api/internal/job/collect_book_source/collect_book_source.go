package collect_book_source

import (
	"context"
	"github.com/hibiken/asynq"
	"jwz_easy/app/api/internal/job"
)

// CollectBookSourceName 采集书籍源数据
var CollectBookSourceName = "collect_book_source"

type CollectBookSourceJob struct {
}

func (c CollectBookSourceJob) Handle(ctx context.Context, task *asynq.Task) error {
	//TODO implement me
	panic("implement me")
}

func NewICollectBookSourceJob() job.Job {
	return CollectBookSourceJob{}
}

type CollectBookSourcePayload struct {
}
