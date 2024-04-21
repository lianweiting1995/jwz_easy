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
		//{
		//	RunTime: "*/3 * * * * *",
		//	Cron:    collect_book.NewICollectBookCron(),
		//},
		//{
		//	RunTime: "*/20 * * * * *",
		//	Cron:    collect_category.NewICollectCategoryCron(),
		//},
		//{
		//	RunTime: "*/10 * * * * *",
		//	Cron:    demo.NewIDemoCron(),
		//},
	}
)
