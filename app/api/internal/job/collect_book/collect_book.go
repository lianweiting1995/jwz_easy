package collect_book

import (
	"context"
	"github.com/hibiken/asynq"
	"jwz_easy/app/api/internal/job"
)

var CollectBookName = "collect_book"

type CollectBookJob struct {
}

func (c CollectBookJob) Handle(ctx context.Context, task *asynq.Task) error {
	//TODO implement me
	panic("implement me")
}

func NewICollectBookJob() job.Job {
	return CollectBookJob{}
}

type CollectBookPayload struct {
}
