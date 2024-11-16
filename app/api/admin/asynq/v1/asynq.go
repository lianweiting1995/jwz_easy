package v1

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/hibiken/asynq"
	"jwz_easy/app/api/internal/model"
	"time"
)

type QueuesReq struct {
	g.Meta `path:"/queues" method:"get" tags:"Admin,Asynq,Queue" Summary:"队列列表"`
}

type QueuesRes struct {
	Queues []*model.QueueStateSnapshot `json:"queues"`
}

type QueueStatsReq struct {
	g.Meta    `path:"/queues/stats" method:"get" tags:"Admin,Asynq,Queue" Summary:"队列统计"`
	StartDate string `p:"start_date"`
	EndDate   string `p:"end_date"`
	Queue     string `p:"queue"`
}

type QueueStatsRes [][]*model.DailyStats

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
	g.Meta   `path:"/task/:queue/:state" method:"get" tags:"Admin,Asynq,Task" Summary:"任务列表"`
	Queue    string `p:"queue" description:"队列名称"`
	State    int    `p:"state" description:"状态"`
	Page     int    `p:"page"`
	PageSize int    `p:"page_size"`
}

type TaskListRes struct {
	Tasks []Task                    `json:"tasks"`
	Stats *model.QueueStateSnapshot `json:"stats"`
}

type Task struct {
	ID            string          `json:"id"`
	Payload       string          `json:"payload"`
	Type          string          `json:"type"`
	State         asynq.TaskState `json:"state"`
	MaxRetry      int             `json:"max_retry"`
	Retried       int             `json:"retried"`
	LastErr       string          `json:"last_err"`
	LastFailedAt  time.Time       `json:"last_failed_at"`
	Timeout       time.Duration   `json:"timeout"`
	Deadline      time.Time       `json:"deadline"`
	NextProcessAt time.Time       `json:"next_process_at"`
	Retention     time.Duration   `json:"retention"`
	CompletedAt   time.Time       `json:"completed_at"`
	Result        string          `json:"result"`
}

type TaskDelReq struct {
	g.Meta  `path:"/task/:queue/:state" method:"delete" tags:"Admin,Asynq,Task" Summary:"删除任务"`
	Queue   string   `p:"queue" description:"队列名称"`
	State   int      `p:"state" description:"状态"`
	TaskId  string   `p:"task_id"`
	TaskIds []string `p:"task_ids"`
	IsAll   bool     `p:"is_all"`
}

type TaskDelRes struct {
}

type TaskCancelReq struct {
	g.Meta  `path:"/task/:queue/:state/cancel" method:"post" tags:"Admin,Asynq,Task" Summary:"任务取消"`
	Queue   string   `p:"queue" description:"队列名称"`
	State   int      `p:"state" description:"状态"`
	TaskId  string   `p:"task_id"`
	TaskIds []string `p:"task_ids"`
	IsAll   bool     `p:"is_all"`
}

type TaskCancelRes struct {
}

type TaskArchiveReq struct {
	g.Meta  `path:"/task/:queue/:state/archive" method:"post" tags:"Admin,Asynq,Task" Summary:"任务归档"`
	Queue   string   `p:"queue" description:"队列名称"`
	State   int      `p:"state" description:"状态"`
	TaskId  string   `p:"task_id"`
	TaskIds []string `p:"task_ids"`
	IsAll   bool     `p:"is_all"`
}

type TaskArchiveRes struct {
}

type TaskRunReq struct {
	g.Meta  `path:"/task/:queue/:state/run" method:"post" tags:"Admin,Asynq,Task" Summary:"任务归档"`
	Queue   string   `p:"queue" description:"队列名称"`
	State   int      `p:"state" description:"状态"`
	TaskId  string   `p:"task_id"`
	TaskIds []string `p:"task_ids"`
	IsAll   bool     `p:"is_all"`
}

type TaskRunRes struct {
}
