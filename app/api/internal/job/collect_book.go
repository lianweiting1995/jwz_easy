package job

import (
	"context"

	"github.com/hibiken/asynq"
)

type CollectBookJob struct {
}

func (c CollectBookJob) Handle(ctx context.Context, task *asynq.Task) error {
	// TODO implement me
	panic("implement me")
}

var CollectBookName = "collect_book"

func NewICollectBookJob() Job {
	return CollectBookJob{}
}

type CollectBookPayload struct {
	CategorySourceId int
	CategoryId       int
	Page             int
}
