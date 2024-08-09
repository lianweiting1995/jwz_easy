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
	JobDetail(ctx context.Context, req *v1.JobDetailReq) (res *v1.JobDetailRes, err error)
	JobPush(ctx context.Context, req *v1.JobPushReq) (res *v1.JobPushRes, err error)
	JobLog(ctx context.Context, req *v1.JobLogReq) (res *v1.JobLogRes, err error)
	JobLogDelete(ctx context.Context, req *v1.JobLogDeleteReq) (res *v1.JobLogDeleteRes, err error)
}
