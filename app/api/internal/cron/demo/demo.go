package demo

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"

	"jwz_easy/app/api/internal/cron"
)

type demoCron struct {
	cron.CronParams
}

func (c *demoCron) Exec(ctx context.Context) (err error) {
	g.Log().Infof(ctx, "invalid cron run, name is %s", c.Name)
	return
}

func NewIDemoCron() cron.IHandle {
	return &demoCron{}
}
