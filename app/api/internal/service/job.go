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
	IJob interface {
		GetJobsWithCache(ctx context.Context) (*model.JobOutput, error)
		UpdateJob(ctx context.Context, input model.UpdateJobInput) (*model.UpdateJobOutput, error)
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
