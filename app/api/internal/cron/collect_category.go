package cron

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"

	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"
)

type CollectCategoryCron struct {
}

func (c CollectCategoryCron) Handle(ctx context.Context) {
	result, err := service.Category().Save(ctx, model.CategoryCreateInput{
		Name: "男生",
	})
	if err != nil {
		g.Log().Errorf(ctx, "%+v", err)
	}
	g.Log().Infof(ctx, "%+v", result)
}

func NewICollectCategoryCron() ICron {
	return CollectCategoryCron{}
}
