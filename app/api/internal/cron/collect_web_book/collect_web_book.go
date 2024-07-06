package collect_web_book

import (
	"golang.org/x/net/context"

	"jwz_easy/app/api/internal/cron"
)

type collectWebBookCron struct {
	cron.CronParams
}

func (c *collectWebBookCron) Exec(ctx context.Context) (err error) {
	// TODO implement me
	panic("implement me")
}

func NewICollectWebBookCron() cron.IHandle {
	return &collectWebBookCron{}
}
