package cron

import (
	"context"
	"encoding/json"
	"time"

	"github.com/gogf/gf/v2/frame/g"

	"jwz_easy/app/api/internal/global"
	"jwz_easy/app/api/internal/job"
)

type DemoCron struct {
}

func (c DemoCron) Handle(ctx context.Context) {
	payload := job.DemoPayload{
		Out: time.Now().String(),
	}
	d, err := json.Marshal(payload)
	if err != nil {
		panic(err)
	}

	err = global.Queue.SendJob(ctx, job.DemoJobName, d)
	if err != nil {
		g.Log().Errorf(ctx, "cron failed !! %+v", err)
	}

	g.Log().Info(ctx, "demo cron run")
}

func NewIDemoCron() ICron {
	return DemoCron{}
}
