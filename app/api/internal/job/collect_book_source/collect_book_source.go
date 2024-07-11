package collect_book_source

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/hibiken/asynq"
	err2 "jwz_easy/app/api/internal/err"
	"jwz_easy/app/api/internal/job"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"
	"net/http"
)

// CollectBookSourceName 采集书籍源数据
var CollectBookSourceName = "job:collect_book_source"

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
	if resp.Status != http.StatusOK {
		return err2.HttpRequestFailed
	}
	err = service.Collect().SaveBookSource(ctx, model.SaveBookSourceInput{
		Data:         resp.Data,
		BookSourceId: payload.CollectSourceId,
	})
	// 书籍不存在，无需抛出异常
	if err != nil && errors.Is(err, err2.CollectNotExistsErr) {
		return nil
	}

	return err
}

func NewICollectBookSourceJob() job.Job {
	return CollectBookSourceJob{}
}

type CollectBookSourcePayload struct {
	CollectSourceId uint
}
