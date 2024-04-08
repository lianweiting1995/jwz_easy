package demo

import (
	"context"
	"encoding/json"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/hibiken/asynq"
	"jwz_easy/app/api/internal/job"
)

// DemoJobName 投递的队列名
var DemoJobName = "job:demo"

type DemoPayload struct {
	Out string
}

type DemoJob struct {
}

func (job DemoJob) Handle(ctx context.Context, t *asynq.Task) error {
	var payload DemoPayload
	err := json.Unmarshal(t.Payload(), &payload)
	g.Log().Errorf(ctx, "handle failed!~!! %+v", err)
	if err != nil {
		return err
	}

	g.Log().Infof(ctx, "demo out [%s]", payload.Out)

	return nil
}

func NewIDemoJob() job.Job {
	return DemoJob{}
}
