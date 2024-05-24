// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package system

import (
	"context"

	"jwz_easy/app/api/api/system/v1"
)

type ISystemV1 interface {
	Ui(ctx context.Context, req *v1.UiReq) (res *v1.UiRes, err error)
}
