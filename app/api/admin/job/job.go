// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package job

import (
	"context"

	"jwz_easy/app/api/admin/job/v1"
)

type IJobV1 interface {
	Jobs(ctx context.Context, req *v1.JobsReq) (res *v1.JobsRes, err error)
	JobRunTime(ctx context.Context, req *v1.JobRunTimeReq) (res *v1.JobRunTimeRes, err error)
	JobTypes(ctx context.Context, req *v1.JobTypesReq) (res *v1.JobTypesRes, err error)
	JobDetail(ctx context.Context, req *v1.JobDetailReq) (res *v1.JobDetailRes, err error)
	JobCreate(ctx context.Context, req *v1.JobCreateReq) (res *v1.JobCreateRes, err error)
	JobSave(ctx context.Context, req *v1.JobSaveReq) (res *v1.JobSaveRes, err error)
	JobPush(ctx context.Context, req *v1.JobPushReq) (res *v1.JobPushRes, err error)
	JobDel(ctx context.Context, req *v1.JobDelReq) (res *v1.JobDelRes, err error)
	CollectWebs(ctx context.Context, req *v1.CollectWebsReq) (res *v1.CollectWebsRes, err error)
	Books(ctx context.Context, req *v1.BooksReq) (res *v1.BooksRes, err error)
	JobLog(ctx context.Context, req *v1.JobLogReq) (res *v1.JobLogRes, err error)
}
