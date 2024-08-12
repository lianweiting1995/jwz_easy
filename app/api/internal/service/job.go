// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/entity"

	"golang.org/x/net/context"
)

type (
	IJob interface {
		GetJobsWithCache(ctx context.Context) (*model.JobOutput, error)
		// CreateJob 新增定时任务
		CreateJob(ctx context.Context, input model.CreateJobInput) error
		// PushJob 投递任务直接运行
		PushJob(ctx context.Context, input model.PushJobInput) error
		UpdateJob(ctx context.Context, input model.UpdateJobInput) (*model.UpdateJobOutput, error)
		// GetCronParams 提取参数
		GetCronParams(ctx context.Context, input model.GetCronParamsInput) (model.ICron, error)
		// CleanCache 清理缓存
		CleanCache(ctx context.Context) error
		// Detail 获取任务详情
		Detail(ctx context.Context, input model.CronDetailInput) (*entity.Job, error)
		// Delete 删除任务
		Delete(ctx context.Context, input model.CronDelInput) error
	}
	IJobLog interface{}
)

var (
	localJob    IJob
	localJobLog IJobLog
)

func Job() IJob {
	if localJob == nil {
		panic("implement not found for interface IJob, forgot register?")
	}
	return localJob
}

func RegisterJob(i IJob) {
	localJob = i
}

func JobLog() IJobLog {
	if localJobLog == nil {
		panic("implement not found for interface IJobLog, forgot register?")
	}
	return localJobLog
}

func RegisterJobLog(i IJobLog) {
	localJobLog = i
}
