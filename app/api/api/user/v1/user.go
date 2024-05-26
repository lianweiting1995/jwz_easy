package v1

import "github.com/gogf/gf/v2/frame/g"

type UserReq struct {
	g.Meta `path:"/user" method:"get" tags:"User" summary:"get user info"`
}

type UserRes struct {
	g.Meta   `mime:"application/json"`
	Nickname string `p:"nickname"`
	Avatar   string `p:"avatar"`
	Id       uint   `p:"id"`
	Email    string `p:"email"`
}

type LoginReq struct {
	g.Meta   `path:"/login" method:"post" tags:"User" summary:"user login"`
	Account  string `v:"required"`
	Password string `v:"required"`
}

type LoginRes struct {
	Token  string `json:"token"`  // 登录token
	Expire int64  `json:"expire"` // 过期时间
}

type LogoutReq struct {
	g.Meta `path:"/logout" method:"post" tags:"User" summary:"user logout"`
}

type LogoutRes struct {
	g.Meta `mime:"application/json"`
}

type SigOutReq struct {
	g.Meta `path:"/sign-out" method:"post" tags:"User" summary:"user sign out"`
}

type SigOutRes struct {
}

type RegisterReq struct {
	g.Meta   `path:"/register" method:"put" tags:"User" summary:"user register"`
	Account  string `v:"required"`
	Password string `v:"required"`
	Code     string `v:"required"`
	Type     int
}

type RegisterRes struct {
	g.Meta `mime:"application/json"`
}
