package cron

import (
	"context"
)

type CollectBookCron struct {
}

func (c CollectBookCron) Handle(ctx context.Context) {
	// fmt.Printf("collect book ")
}

func NewICollectBookCron() ICron {
	return CollectBookCron{}
}
