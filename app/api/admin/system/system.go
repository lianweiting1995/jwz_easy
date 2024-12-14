// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package system

import (
	"context"

	"jwz_easy/app/api/admin/system/v1"
)

type ISystemV1 interface {
	SystemConfig(ctx context.Context, req *v1.SystemConfigReq) (res *v1.SystemConfigRes, err error)
	SystemConfigSave(ctx context.Context, req *v1.SystemConfigSaveReq) (res *v1.SystemConfigSaveRes, err error)
	File(ctx context.Context, req *v1.FileReq) (res *v1.FileRes, err error)
	Info(ctx context.Context, req *v1.InfoReq) (res *v1.InfoRes, err error)
}
