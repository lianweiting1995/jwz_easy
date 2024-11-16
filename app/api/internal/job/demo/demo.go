package demo

import (
	"context"
	"encoding/json"
	"github.com/gogf/gf/v2/frame/g"
	"jwz_easy/app/api/internal/job"
)

// DemoJobName 投递的队列名
var DemoJobName = "job:demo"

type DemoPayload struct {
	Out string
}

type DemoJob struct {
}

func (job DemoJob) Exec(ctx context.Context, data []byte) error {
	var payload DemoPayload
	err := json.Unmarshal(data, &payload)
	g.Log().Errorf(ctx, "handle failed!~!! %+v", err)
	if err != nil {
		return err
	}

	g.Log().Infof(ctx, "demo out [%s]", payload.Out)

	return nil
}

func NewIDemoJob() job.IHandle {
	return DemoJob{}
}
