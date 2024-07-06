package collect_cover

import (
	"context"

	"jwz_easy/app/api/internal/cron"
)

type collectCoverCron struct {
	*cron.Config
}

func (c *collectCoverCron) Handle(ctx context.Context) {
	// TODO implement me
	panic("implement me")
}

func NewICollectCoverJob() cron.ICron {
	return &collectCoverCron{}
}
