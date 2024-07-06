package collect_web_book

import (
	"encoding/json"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"golang.org/x/net/context"

	"jwz_easy/app/api/internal/composer/queue"
	"jwz_easy/app/api/internal/cron"
	"jwz_easy/app/api/internal/job/collect_web_book"
	"jwz_easy/app/api/internal/model"
)

type collectWebBookCron struct {
	cron.CronParams
}

func (c *collectWebBookCron) Exec(ctx context.Context) (err error) {
	var data model.CollectWebBookCron
	err = json.Unmarshal([]byte(c.Params), &data)
	if err != nil {
		return
	}
	if data.StartIndex > data.EndIndex {
		return gerror.New("start gt end")
	}
	q := queue.NewQueue()
	for i := data.StartIndex; i < data.EndIndex; i++ {
		err = q.SendDelayJob(context.Background(),
			collect_web_book.CollectWebBookJobName,
			collect_web_book.CollectWebBookPayload{},
			time.Duration(i)*time.Second)
		if err != nil {
			return
		}
	}

	return
}

func NewICollectWebBookCron() cron.IHandle {
	return &collectWebBookCron{}
}
