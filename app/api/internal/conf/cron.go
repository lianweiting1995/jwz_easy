package conf

import (
	"jwz_easy/app/api/internal/cron"
)

type CronParams struct {
	RunTime string
	Cron    cron.ICron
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
		//	Cron:    demo.NewIDemoCron(),
		//},
	}
)
