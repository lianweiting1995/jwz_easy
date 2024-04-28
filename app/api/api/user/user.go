// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package user

import (
	"context"

	"jwz_easy/app/api/api/user/v1"
)

type IUserV1 interface {
	UserReadHistory(ctx context.Context, req *v1.UserReadHistoryReq) (res *v1.UserReadHistoryRes, err error)
	User(ctx context.Context, req *v1.UserReq) (res *v1.UserRes, err error)
	UserDetail(ctx context.Context, req *v1.UserDetailReq) (res *v1.UserDetailRes, err error)
}
