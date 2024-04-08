package v1

import "github.com/gogf/gf/v2/frame/g"

type UserReq struct {
	g.Meta `path:"/user" method:"get" tags:"User" summary:"get user list"`
}

type UserRes struct {
	g.Meta `mime:"application/json"`
}

type UserDetailReq struct {
	g.Meta `path:"/user/detail" method:"get" tags:"User" summary:"get user detail"`
}

type UserDetailRes struct {
	g.Meta `mime:"application/json"`
}
