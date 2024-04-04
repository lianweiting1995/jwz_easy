package cron

import (
	"context"
)

type ICron interface {
	Handle(ctx context.Context)
}

type CronParams struct {
	RunTime string
	Cron    ICron
}

var (
	Crons = []CronParams{
		// {
		// 	RunTime: "*/5 * * * * *",
		// 	Cron:    NewICollectBookCron(),
		// },
		// {
		// 	RunTime: "*/5 * * * * *",
		// 	Cron:    NewICollectCategoryCron(),
		// },
		//{
		//	RunTime: "*/10 * * * * *",
		//	Cron:    NewIDemoCron(),
		//},
	}
)
