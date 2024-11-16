// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"jwz_easy/app/api/internal/model"

	"golang.org/x/net/context"
)

type (
	IAsynq interface {
		Queues(ctx context.Context) ([]*model.QueueStateSnapshot, error)
		QueueInfo(ctx context.Context, input model.QueueInput) (*model.QueueInfoOutput, error)
		QueueCon(ctx context.Context, input model.QueueInput) error
		QueueStates(ctx context.Context, input model.QueueStateInput) (*model.QueueStateOutput, error)
		TaskList(ctx context.Context, input model.TaskListInput) (*model.TaskListOutput, error)
		TaskDelete(ctx context.Context, input model.TaskInput) error
		TaskDeleteAll(ctx context.Context, input model.TaskInput) error
		TaskBatchDelete(ctx context.Context, input model.TaskBatchInput) error
		TaskRun(ctx context.Context, input model.TaskInput) error
		TaskRunAll(ctx context.Context, input model.TaskInput) error
		TaskBatchRun(ctx context.Context, input model.TaskBatchInput) error
		TaskArchive(ctx context.Context, input model.TaskInput) error
		TaskArchiveAll(ctx context.Context, input model.TaskInput) error
		TaskBatchArchive(ctx context.Context, input model.TaskBatchInput) error
		TaskCancel(ctx context.Context, input model.TaskInput) error
		TaskCancelAll(ctx context.Context, input model.TaskInput) error
		TaskBatchCancel(ctx context.Context, input model.TaskBatchInput) error
	}
)

var (
	localAsynq IAsynq
)

func Asynq() IAsynq {
	if localAsynq == nil {
		panic("implement not found for interface IAsynq, forgot register?")
	}
	return localAsynq
}

func RegisterAsynq(i IAsynq) {
	localAsynq = i
}
