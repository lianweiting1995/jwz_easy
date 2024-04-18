package collect_book_source

import (
	"context"
	"encoding/json"
	"github.com/hibiken/asynq"
	"jwz_easy/app/api/internal/job"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"
)

// CollectBookSourceName 采集书籍源数据
var CollectBookSourceName = "collect_book_source"

type CollectBookSourceJob struct {
}

func (c CollectBookSourceJob) Handle(ctx context.Context, task *asynq.Task) error {
	var payload CollectBookSourcePayload
	err := json.Unmarshal(task.Payload(), &payload)
	if err != nil {
		return err
	}

	resp, err := service.Collect().GetBookSource(ctx, model.GetBookSourceInput{
		BookSourceId: payload.CollectSourceId,
	})
	if err != nil {
		return err
	}
	err = service.Collect().SaveBookSource(ctx, model.SaveBookSourceInput{
		Data:   resp.Data,
		BookId: payload.BookId,
	})

	return err
}

func NewICollectBookSourceJob() job.Job {
	return CollectBookSourceJob{}
}

type CollectBookSourcePayload struct {
	CollectSourceId uint
	BookId          uint
}
