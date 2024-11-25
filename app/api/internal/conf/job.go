package conf

import (
	"jwz_easy/app/api/internal/job"
	"jwz_easy/app/api/internal/job/batch_update_book"
	"jwz_easy/app/api/internal/job/collect_book_source"
	"jwz_easy/app/api/internal/job/collect_web_book"
	"jwz_easy/app/api/internal/job/cover_source_chapter"
	"jwz_easy/app/api/internal/job/demo"
	"jwz_easy/app/api/internal/job/download_content"
	"jwz_easy/app/api/internal/job/download_pic"
	"jwz_easy/app/api/internal/job/migrate"
	"jwz_easy/app/api/internal/job/push_download_book_job"
	"jwz_easy/app/api/internal/job/robot"
	"jwz_easy/app/api/internal/job/update_book"
)

// Jobs 初始化加载任务
var Jobs = map[string]any{
	demo.DemoJobName:                               job.NewIJob().SetHandle(demo.NewIDemoJob()),
	robot.RobotJobName:                             job.NewIJob().SetHandle(robot.NewIRobotJob()),
	collect_book_source.CollectBookSourceName:      job.NewIJob().SetHandle(collect_book_source.NewICollectBookSourceJob()),
	download_pic.DownloadPicJobName:                job.NewIJob().SetHandle(download_pic.NewIDownloadPicJob()),
	update_book.UpdateBookJobName:                  job.NewIJob().SetHandle(update_book.NewIUpdateBookJob()),
	collect_web_book.CollectWebBookJobName:         job.NewIJob().SetHandle(collect_web_book.NewICollectWebBookJob()),
	download_content.DownloadContentName:           job.NewIJob().SetHandle(download_content.NewIDownloadContentJob()),
	push_download_book_job.PushDownloadBookJobName: job.NewIJob().SetHandle(push_download_book_job.NewIPushDownloadBookJobJob()),
	cover_source_chapter.CoverSourceChapterJobName: job.NewIJob().SetHandle(cover_source_chapter.NewICoverSourceChapterJob()),
	migrate.DataMigrateJobName:                     job.NewIJob().SetHandle(migrate.NewIMigrateJob()),
	batch_update_book.BatchUpdateBookJobName:       job.NewIJob().SetHandle(batch_update_book.NewIBatchUpdateBookJob()),
}
