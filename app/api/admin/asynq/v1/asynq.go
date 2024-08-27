package v1

import (
	"github.com/gogf/gf/v2/frame/g"
	"jwz_easy/app/api/internal/model"
)

type QueuesReq struct {
	g.Meta `path:"/queues" method:"get" tags:"Admin,Asynq,Queue" Summary:"队列列表"`
}

type QueuesRes struct {
	Queues []*model.QueueStateSnapshot `json:"queues"`
}

type QueueStatsReq struct {
	g.Meta `path:"/queues/stats" method:"get" tags:"Admin,Asynq,Queue" Summary:"队列统计"`
}

type QueueStatsRes map[string][]*model.DailyStats

type QueuePauseReq struct {
	g.Meta `path:"/queue/pause/:queue" method:"put" tags:"Admin,Asynq,Queue" Summary:"暂停队列"`
	Queue  string `p:"queue"`
}

type QueuePauseRes struct {
}

type QueueResumeReq struct {
	g.Meta `path:"/queue/resume/:queue" method:"put" tags:"Admin,Asynq,Queue" Summary:"恢复队列执行"`
	Queue  string `p:"queue"`
}

type QueueResumeRes struct {
}

type QueueDelReq struct {
	g.Meta `path:"/queue/:queue" method:"delete" tags:"Admin,Asynq,Queue" Summary:"删除队列"`
	Queue  string `p:"queue"`
}

type QueueDelRes struct {
}

type TaskListReq struct {
	g.Meta   `path:"/task/:name/:state" method:"get" tags:"Admin,Asynq,Task" Summary:"任务列表"`
	Name     string `p:"name" summary:"队列名称"`
	State    int    `p:"state" summary:"队列"`
	Page     int    `p:"page"`
	PageSize int    `p:"page_size"`
}

type TaskListRes struct {
}
