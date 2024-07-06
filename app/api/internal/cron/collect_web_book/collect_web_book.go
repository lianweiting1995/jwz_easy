package collect_web_book

import (
	"golang.org/x/net/context"

	"jwz_easy/app/api/internal/cron"
)

type collectWebBookCron struct {
	*cron.Config
}

func (c *collectWebBookCron) Handle(ctx context.Context) {
	// TODO implement me
	panic("implement me")
}

func NewICollectWebBookCron() cron.ICron {
	return &collectWebBookCron{}
}
