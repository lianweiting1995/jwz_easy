// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package system

import (
	"context"

	"jwz_easy/app/api/admin/system/v1"
)

type ISystemV1 interface {
	File(ctx context.Context, req *v1.FileReq) (res *v1.FileRes, err error)
	Login(ctx context.Context, req *v1.LoginReq) (res *v1.LoginRes, err error)
}
