package collect_book

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"jwz_easy/app/api/internal/composer/queue"
	"jwz_easy/app/api/internal/cron"
	"jwz_easy/app/api/internal/job/collect_book_source"

	"github.com/gogf/gf/v2/frame/g"
)

type collectBookCron struct {
	*cron.Config
}

const maxId = 1536007

func (c *collectBookCron) Handle(ctx context.Context) {
	key := fmt.Sprintf("collect_book")
	v, err := g.Redis().HGetAll(ctx, key)
	if err != nil {
		g.Log().Error(ctx, err)
		return
	}
	// 起始爬取点
	id := 2681
	if v.Val() != nil {
		data := v.Map()
		// 获取下一次采集时间
		if now, ok := data["time"]; ok {
			if t, ok := now.(string); ok {
				ts, err := strconv.Atoi(t)
				if err != nil {
					g.Log().Error(ctx, err)
					return
				}
				if int64(ts) > time.Now().Unix() {
					tt := time.Unix(int64(ts), 0)
					g.Log("cron").Infof(ctx, "【collect book cron 】 wait exec, next exec is %s", tt.Format(time.DateTime))
					return
				}
			}
		}
		if vId, ok := data["id"]; ok {
			if idS, ok := vId.(string); ok {
				vIdInt, err := strconv.Atoi(idS)
				if err != nil {
					g.Log().Error(ctx, err)
					return
				}
				id = vIdInt
			}
		}
	}
	if id >= maxId {
		g.Log().Warning(ctx, "collect id is max")
		return
	}
	limit := 500
	for i := id; i < id+limit; i++ {
		q := queue.NewQueue()
		err = q.SendJob(ctx, collect_book_source.CollectBookSourceName, collect_book_source.CollectBookSourcePayload{
			CollectSourceId: uint(i),
		})
		if err != nil {
			g.Log().Error(ctx, err)
			return
		}
	}
	// 添加下一次投递采集的时间
	_, err = g.Redis().HSet(ctx, key, map[string]interface{}{
		"time": time.Now().Add(2 * time.Minute).Unix(),
		"page": id + limit,
	})
	if err != nil {
		g.Log().Error(ctx, err)
	}
}

// NewICollectBookCron 采集书籍任务，定时采集，检测任务是否异常没有执行
func NewICollectBookCron() cron.ICron {
	return &collectBookCron{}
}
