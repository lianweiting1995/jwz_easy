package conf

import (
	"jwz_easy/app/api/internal/const/job"
	"jwz_easy/app/api/internal/cron"
	"jwz_easy/app/api/internal/cron/collect_book"
	"jwz_easy/app/api/internal/cron/collect_web_book"
	"jwz_easy/app/api/internal/cron/demo"
	"jwz_easy/app/api/internal/cron/update_book"
)

func Cron(t int) cron.ICron {
	var handle cron.IHandle
	switch t {
	case job.JobTypeCollectWebBook:
		handle = collect_web_book.NewICollectWebBookCron()
	case job.JobTypeCollectSource:
		handle = collect_book.NewICollectBookCron()
	case job.JobTypeBookUpdate:
		handle = update_book.NewIUpdateBookCron()
	case job.JobTypeCollectCover:
		handle = collect_book.NewICollectBookCron()
	default:
		handle = demo.NewIDemoCron()
	}

	return &cron.Config{
		Exec:    handle,
		JobType: t,
	}
}
