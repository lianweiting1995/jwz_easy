// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package dashboard

import (
	"context"

	"jwz_easy/app/api/admin/dashboard/v1"
)

type IDashboardV1 interface {
	Dashboard(ctx context.Context, req *v1.DashboardReq) (res *v1.DashboardRes, err error)
}
