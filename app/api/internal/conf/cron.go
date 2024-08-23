package conf

import (
	"jwz_easy/app/api/internal/const/job"
	"jwz_easy/app/api/internal/cron"
	"jwz_easy/app/api/internal/cron/analysis_category_count"
	"jwz_easy/app/api/internal/cron/collect_book"
	"jwz_easy/app/api/internal/cron/collect_web_book"
	"jwz_easy/app/api/internal/cron/demo"
	"jwz_easy/app/api/internal/cron/download_book"
	"jwz_easy/app/api/internal/cron/download_book_cover"
	"jwz_easy/app/api/internal/cron/update_book"
	"jwz_easy/app/api/internal/cron/update_rank_list"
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
	case job.JobTypeBookCoverDownload:
		handle = download_book_cover.NewIDownloadBookCoverCron()
	case job.JobTypeUpdateRankList:
		handle = update_rank_list.NewIUpdateRankListCron()
	case job.JobTypeDownloadBook:
		handle = download_book.NewIDownloadBookCron()
	case job.JobTypeUpdateCategoryNum:
		handle = analysis_category_count.NewIAnalysisCategoryCountCron()
	default:
		handle = demo.NewIDemoCron()
	}

	return &cron.Config{
		Exec:    handle,
		JobType: t,
	}
}
