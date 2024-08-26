package cache_data

import (
	"context"
	"encoding/json"
	"jwz_easy/app/api/internal/const/sex"
	"jwz_easy/app/api/internal/cron"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"
)

// 缓存排行版数据
type cacheRankListCron struct {
	cron.CronParams
}

func (c *cacheRankListCron) Exec(ctx context.Context) (err error) {
	var data model.UpdateRankListCron
	err = json.Unmarshal([]byte(c.Params), &data)
	if err != nil {
		return
	}

	for _, val := range data.Items {
		switch val {
		case "update":
			_, err = service.Book().CacheRankWithUpdate(ctx, model.CacheRankInput{})
			if err == nil {
				_, err = service.Book().CacheRankWithUpdate(ctx, model.CacheRankInput{
					Sex: sex.SexBoy,
				})
			}
			if err == nil {
				_, err = service.Book().CacheRankWithUpdate(ctx, model.CacheRankInput{
					Sex: sex.SexGirl,
				})
			}
		case "finish":
			_, err = service.Book().CacheRankWithFinish(ctx, model.CacheRankInput{})
			if err == nil {
				_, err = service.Book().CacheRankWithFinish(ctx, model.CacheRankInput{
					Sex: sex.SexBoy,
				})
			}
			if err == nil {
				_, err = service.Book().CacheRankWithFinish(ctx, model.CacheRankInput{
					Sex: sex.SexGirl,
				})
			}
		case "recommend":
			_, err = service.Book().CacheRankWithRecommend(ctx, model.CacheRankInput{})
			if err == nil {
				_, err = service.Book().CacheRankWithRecommend(ctx, model.CacheRankInput{
					Sex: sex.SexBoy,
				})
			}
			if err == nil {
				_, err = service.Book().CacheRankWithRecommend(ctx, model.CacheRankInput{
					Sex: sex.SexGirl,
				})
			}
		case "new":
			_, err = service.Book().CacheRankWithNew(ctx, model.CacheRankInput{})
			if err == nil {
				_, err = service.Book().CacheRankWithNew(ctx, model.CacheRankInput{
					Sex: sex.SexBoy,
				})
			}
			if err == nil {
				_, err = service.Book().CacheRankWithNew(ctx, model.CacheRankInput{
					Sex: sex.SexGirl,
				})
			}
		}
	}

	return nil
}

func NewIUpdateRankListCron() cron.IHandle {
	return &cacheRankListCron{}
}
