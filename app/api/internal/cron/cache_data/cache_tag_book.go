package cache_data

import (
	"encoding/json"
	"github.com/gogf/gf/v2/database/gredis"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/cron"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/helper"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/entity"
	"jwz_easy/app/api/internal/service"
	"sync"
)

// 缓存标签下的书籍
type cacheTagBookCron struct {
	cron.CronParams
}

func (c cacheTagBookCron) Exec(ctx context.Context) (err error) {
	var params model.CacheTagBookCron
	err = json.Unmarshal([]byte(c.Params), &params)
	if err != nil {
		return gerror.Cause(err)
	}

	var tags []entity.BookTag
	err = dao.BookTag.Ctx(ctx).Scan(&tags)
	if err != nil {
		return gerror.Cause(err)
	}

	wg := sync.WaitGroup{}
	ch := make(chan int, 20)

	for _, tag := range tags {
		ch <- 1
		wg.Add(1)
		go func(tag entity.BookTag) {
			g.Log().Infof(ctx, "collect tag [%d] sex [%d]", tag.Id, params.Sex)
			var err error
			defer func() {
				if err != nil {
					g.Log().Errorf(ctx, "collect tag [%d] sex [%d] failed ! %+v", tag.Id, params.Sex, err)
				} else {
					g.Log().Infof(ctx, "collect tag [%d] sex [%d] success", tag.Id, params.Sex)
				}
				<-ch
				wg.Done()
			}()
			key := service.BookTag().TagBookKey(tag.Id, params.Sex)
			output, err := service.Book().List(ctx, model.BookListInput{
				TagId:    int(tag.Id),
				Sex:      params.Sex,
				PageSize: 200,
			})
			if err != nil {
				return
			}
			_, err = g.Redis().Del(ctx, key)
			if err != nil {
				return
			}
			if len(output.Books) > 0 {
				var index float64 = 0
				members := helper.Iterate[model.Book, gredis.ZAddMember](output.Books, func(book model.Book) gredis.ZAddMember {
					index++
					return gredis.ZAddMember{
						Score:  index,
						Member: book,
					}
				})
				if len(members) > 1 {
					_, err = g.Redis().ZAdd(ctx, key, &gredis.ZAddOption{}, members[0], members[1:]...)
				} else {
					_, err = g.Redis().ZAdd(ctx, key, &gredis.ZAddOption{}, members[0])
				}
			}
		}(tag)
	}

	wg.Wait()

	return nil
}

func NewICacheTagBookCron() cron.IHandle {
	return &cacheTagBookCron{}
}
