package cache_data

import (
	"encoding/json"
	"github.com/gogf/gf/v2/errors/gerror"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/cron"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"
)

type CacheCategoryTagCron struct {
	cron.CronParams
}

func (c CacheCategoryTagCron) Exec(ctx context.Context) (err error) {
	var params model.CacheCategoryTagCron
	err = json.Unmarshal([]byte(c.Params), &params)
	if err != nil {
		return gerror.Cause(err)
	}

	// 获取分类数据
	err = service.Category().CacheCategoryTags(ctx, model.CacheCategoryTagsInput{
		Sex: params.Sex,
	})

	return gerror.Cause(err)
}

func NewICacheCategoryTagCron() cron.IHandle {
	return &CacheCategoryTagCron{}
}
