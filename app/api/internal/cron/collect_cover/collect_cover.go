package collect_cover

import (
	"context"

	"jwz_easy/app/api/internal/cron"
)

type collectCoverCron struct {
	cron.CronParams
}

func (c *collectCoverCron) Exec(ctx context.Context) (err error) {
	// TODO implement me
	panic("implement me")
}

func NewICollectCoverJob() cron.IHandle {
	return &collectCoverCron{}
}
