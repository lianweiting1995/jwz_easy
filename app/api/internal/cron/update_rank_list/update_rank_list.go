package update_rank_list

import (
	"context"
	"encoding/json"
	"jwz_easy/app/api/internal/cron"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"
)

type updateRankListCron struct {
	cron.CronParams
}

func (c *updateRankListCron) Exec(ctx context.Context) (err error) {
	var data model.UpdateRankListCron
	err = json.Unmarshal([]byte(c.Params), &data)
	if err != nil {
		return
	}

	for _, val := range data.Items {
		switch val {
		case "update":
			_, err = service.Book().CacheRankWithUpdate(ctx, model.CacheRankInput{})
		case "finish":
			_, err = service.Book().CacheRankWithFinish(ctx, model.CacheRankInput{})
		case "recommend":
			_, err = service.Book().CacheRankWithRecommend(ctx, model.CacheRankInput{})
		case "new":
			_, err = service.Book().CacheRankWithNew(ctx, model.CacheRankInput{})
		}
	}

	return nil
}

func NewIUpdateRankListCron() cron.IHandle {
	return &updateRankListCron{}
}
