package cron

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
)

type CollectBookCron struct {
}

func (c CollectBookCron) Handle(ctx context.Context) {
	key := "collect_page"
	lastPage, err := g.Redis().Get(ctx, key)
	if err != nil {
		g.Log().Errorf(ctx, "%+v", err)
	}

	g.Log().Infof(ctx, "%+v", lastPage.Int())

	_, err = g.Redis().Set(ctx, key, lastPage.Int()+1)
	if err != nil {
		g.Log().Errorf(ctx, "%+v", err)
	}
}

func NewICollectBookCron() ICron {
	return CollectBookCron{}
}
