// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package asynq

import (
	"context"

	"jwz_easy/app/api/admin/asynq/v1"
)

type IAsynqV1 interface {
	Queues(ctx context.Context, req *v1.QueuesReq) (res *v1.QueuesRes, err error)
	QueueStats(ctx context.Context, req *v1.QueueStatsReq) (res *v1.QueueStatsRes, err error)
	QueuePause(ctx context.Context, req *v1.QueuePauseReq) (res *v1.QueuePauseRes, err error)
	QueueResume(ctx context.Context, req *v1.QueueResumeReq) (res *v1.QueueResumeRes, err error)
	QueueDel(ctx context.Context, req *v1.QueueDelReq) (res *v1.QueueDelRes, err error)
	TaskList(ctx context.Context, req *v1.TaskListReq) (res *v1.TaskListRes, err error)
}
