package cron

import (
	"context"
	"github.com/gogf/gf/v2/frame/g"
)

type DemoCron struct {
}

func (c DemoCron) Handle(ctx context.Context) {
	g.Log().Info(ctx, "demo cron run")
}

func NewIDemoCron() ICron {
	return DemoCron{}
}
