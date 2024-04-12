package collect_book

import (
	"context"
	"fmt"
	"jwz_easy/app/api/internal/composer/queue"
	"jwz_easy/app/api/internal/cron"
	"jwz_easy/app/api/internal/job/collect_category_book"
	"strconv"
	"time"

	"github.com/gogf/gf/v2/frame/g"

	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/model/entity"
)

type CollectBookCron struct {
}

func (c CollectBookCron) Handle(ctx context.Context) {
	result, err := dao.Category.Ctx(ctx).Where("pid > 0").All()
	if err != nil {
		g.Log().Error(ctx, err)
		return
	}

	var cates []entity.Category
	err = result.Structs(&cates)

	if err != nil {
		g.Log().Error(ctx, err)
		return
	}

	for _, cateVal := range cates {
		key := fmt.Sprintf("collect_category_book:%d", cateVal.SourceId)
		v, err := g.Redis().HGetAll(ctx, key)
		if err != nil {
			g.Log().Error(ctx, err)
			continue
		}
		page := 1
		if v.Val() != nil {
			data := v.Map()
			// 获取下一次采集时间
			if now, ok := data["time"]; ok {
				if t, ok := now.(string); ok {
					ts, err := strconv.Atoi(t)
					if err != nil {
						g.Log().Error(ctx, err)
						continue
					}
					if int64(ts) > time.Now().Unix() {
						continue
					}
				}
			}
			if p, ok := data["page"]; ok {
				if pi, ok := p.(string); ok {
					p, err := strconv.Atoi(pi)
					if err != nil {
						g.Log().Error(ctx, err)
						continue
					}
					page = p
				}
			}
		}

		// 添加下一次投递采集的时间
		_, err = g.Redis().HSet(ctx, key, map[string]interface{}{
			"time": time.Now().Add(10 * time.Minute).Unix(),
			"page": page,
		})
		if err != nil {
			g.Log().Error(ctx, err)
			continue
		}
		q := queue.NewQueue()
		err = q.SendJob(ctx, collect_category_book.CollectCategoryBookName, collect_category_book.CollectCategoryBookPayload{
			CategorySourceId: int(cateVal.SourceId),
			Page:             page,
		})
		if err != nil {
			g.Log().Error(ctx, err)
			return
		}
	}
}

// NewICollectBookCron 采集书籍任务，定时采集，检测任务是否异常没有执行
func NewICollectBookCron() cron.ICron {
	return CollectBookCron{}
}
