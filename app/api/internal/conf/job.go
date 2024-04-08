package conf

import (
	"jwz_easy/app/api/internal/job/collect_book"
	"jwz_easy/app/api/internal/job/demo"
	"jwz_easy/app/api/internal/job/robot"
)

var Jobs = map[string]any{
	demo.DemoJobName:             demo.NewIDemoJob(),
	robot.RobotJobName:           robot.NewIRobotJob(),
	collect_book.CollectBookName: collect_book.NewICollectBookJob(),
}
