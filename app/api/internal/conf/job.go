package conf

import (
	"jwz_easy/app/api/internal/job/collect_book_source"
	"jwz_easy/app/api/internal/job/demo"
	"jwz_easy/app/api/internal/job/download_pic"
	"jwz_easy/app/api/internal/job/robot"
)

// Jobs 初始化加载任务
var Jobs = map[string]any{
	demo.DemoJobName:                          demo.NewIDemoJob(),
	robot.RobotJobName:                        robot.NewIRobotJob(),
	collect_book_source.CollectBookSourceName: collect_book_source.NewICollectBookSourceJob(),
	download_pic.DownloadPicJobName:           download_pic.NewIDownloadPicJob(),
}
