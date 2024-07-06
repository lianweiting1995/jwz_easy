package conf

import (
	"jwz_easy/app/api/internal/const/job"
	"jwz_easy/app/api/internal/cron"
	"jwz_easy/app/api/internal/cron/collect_book"
	"jwz_easy/app/api/internal/cron/collect_web_book"
	"jwz_easy/app/api/internal/cron/demo"
	"jwz_easy/app/api/internal/cron/update_book"
)

type CronParams struct {
	RunTime string
	Cron    cron.ICron
}

func Cron(t int) cron.ICron {
	switch t {
	case job.JobTypeCollectWebBook:
		return collect_web_book.NewICollectWebBookCron()
	case job.JobTypeCollectSource:
		return collect_book.NewICollectBookCron()
	case job.JobTypeBookUpdate:
		return update_book.NewIUpdateBookCron()
	case job.JobTypeCollectCover:
		return collect_book.NewICollectBookCron()
	default:
		return demo.NewIDemoCron()
	}
}
