package conf

import (
	"jwz_easy/app/api/internal/const/job"
	"jwz_easy/app/api/internal/cron"
	"jwz_easy/app/api/internal/cron/cache_data"
	"jwz_easy/app/api/internal/cron/collect"
	"jwz_easy/app/api/internal/cron/demo"
	"jwz_easy/app/api/internal/cron/download"
	"jwz_easy/app/api/internal/cron/update_data"
)

func Cron(t int) cron.ICron {
	var handle cron.IHandle
	switch t {
	case job.JobTypeCollectWebBook:
		handle = collect.NewICollectWebBookCron()
	case job.JobTypeCollectSource:
		handle = collect.NewICollectBookCron()
	case job.JobTypeBookUpdate:
		handle = update_data.NewIUpdateBookCron()
	case job.JobTypeCollectCover:
		handle = collect.NewICollectBookCron()
	case job.JobTypeBookCoverDownload:
		handle = download_book.NewIDownloadBookCoverCron()
	case job.JobTypeUpdateRankList:
		handle = cache_data.NewIUpdateRankListCron()
	case job.JobTypeDownloadBook:
		handle = download_book.NewIDownloadBookCron()
	case job.JobTypeUpdateCategoryNum:
		handle = update_data.NewIAnalysisCategoryCountCron()
	case job.JobTypeCacheTagBook:
		handle = cache_data.NewICacheTagBookCron()
	case job.JobTypeCacheCategoryTag:
		handle = cache_data.NewICacheCategoryTagCron()
	default:
		handle = demo.NewIDemoCron()
	}

	return &cron.Config{
		Exec:    handle,
		JobType: t,
	}
}
