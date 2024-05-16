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
	GetReadHistory(ctx context.Context, req *v1.GetReadHistoryReq) (res *v1.GetReadHistoryRes, err error)
	User(ctx context.Context, req *v1.UserReq) (res *v1.UserRes, err error)
	Login(ctx context.Context, req *v1.LoginReq) (res *v1.LoginRes, err error)
	Logout(ctx context.Context, req *v1.LogoutReq) (res *v1.LogoutRes, err error)
	SigOut(ctx context.Context, req *v1.SigOutReq) (res *v1.SigOutRes, err error)
	Register(ctx context.Context, req *v1.RegisterReq) (res *v1.RegisterRes, err error)
}
