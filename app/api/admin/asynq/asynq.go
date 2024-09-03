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
	TaskDel(ctx context.Context, req *v1.TaskDelReq) (res *v1.TaskDelRes, err error)
	TaskCancel(ctx context.Context, req *v1.TaskCancelReq) (res *v1.TaskCancelRes, err error)
	TaskArchive(ctx context.Context, req *v1.TaskArchiveReq) (res *v1.TaskArchiveRes, err error)
	TaskRun(ctx context.Context, req *v1.TaskRunReq) (res *v1.TaskRunRes, err error)
}
