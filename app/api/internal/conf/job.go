package conf

import (
	"jwz_easy/app/api/internal/job/collect_book_source"
	"jwz_easy/app/api/internal/job/collect_web_book"
	"jwz_easy/app/api/internal/job/demo"
	"jwz_easy/app/api/internal/job/download_content"
	"jwz_easy/app/api/internal/job/download_pic"
	"jwz_easy/app/api/internal/job/push_download_book_job"
	"jwz_easy/app/api/internal/job/robot"
	"jwz_easy/app/api/internal/job/update_book"
)

// Jobs 初始化加载任务
var Jobs = map[string]any{
	demo.DemoJobName:                               demo.NewIDemoJob(),
	robot.RobotJobName:                             robot.NewIRobotJob(),
	collect_book_source.CollectBookSourceName:      collect_book_source.NewICollectBookSourceJob(),
	download_pic.DownloadPicJobName:                download_pic.NewIDownloadPicJob(),
	update_book.UpdateBookJobName:                  update_book.NewIUpdateBookJob(),
	collect_web_book.CollectWebBookJobName:         collect_web_book.NewICollectWebBookJob(),
	download_content.DownloadContentName:           download_content.NewIDownloadContentJob(),
	push_download_book_job.PushDownloadBookJobName: push_download_book_job.NewIPushDownloadBookJobJob(),
}
