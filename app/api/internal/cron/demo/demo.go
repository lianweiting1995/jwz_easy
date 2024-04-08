package demo

import (
	"context"
	"github.com/gogf/gf/v2/frame/g"
	"jwz_easy/app/api/internal/cron"
)

type DemoCron struct {
}

func (c DemoCron) Handle(ctx context.Context) {
	g.Log().Info(ctx, "demo cron run")
}

func NewIDemoCron() cron.ICron {
	return DemoCron{}
}
