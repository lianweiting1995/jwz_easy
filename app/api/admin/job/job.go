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
	JobUpdate(ctx context.Context, req *v1.JobUpdateReq) (res *v1.JobUpdateRes, err error)
}
