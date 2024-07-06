package demo

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"

	"jwz_easy/app/api/internal/cron"
)

type demoCron struct {
	cron.Config
}

func (c *demoCron) Handle(ctx context.Context) {
	g.Log().Infof(ctx, "invalid cron run. current name is [%s]", c.Name())
}

func NewIDemoCron() cron.ICron {
	return &demoCron{}
}
