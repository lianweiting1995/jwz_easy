package conf

import (
	"jwz_easy/app/api/internal/cron"
	"jwz_easy/app/api/internal/cron/collect_book"
	"jwz_easy/app/api/internal/cron/collect_category"
)

type CronParams struct {
	RunTime string
	Cron    cron.ICron
}

var (
	Crons = []CronParams{
		{
			RunTime: "*/3 * * * * *",
			Cron:    collect_book.NewICollectBookCron(),
		},
		{
			RunTime: "*/20 * * * * *",
			Cron:    collect_category.NewICollectCategoryCron(),
		},
		//{
		//	RunTime: "*/10 * * * * *",
		//	Cron:    demo.NewIDemoCron(),
		//},
	}
)
