package collect_book

import (
	"context"
	"jwz_easy/app/api/internal/job"

	"github.com/hibiken/asynq"
)

type CollectBookJob struct {
}

var collectDetailUrl = ""

func (c CollectBookJob) Handle(ctx context.Context, task *asynq.Task) error {
	// TODO implement me
	panic("implement me")
}

func requestDetail() {

}

var CollectBookName = "collect_book"

func NewICollectBookJob() job.Job {
	return CollectBookJob{}
}

type CollectBookPayload struct {
	CategorySourceId int
	CategoryId       int
	Page             int
}
