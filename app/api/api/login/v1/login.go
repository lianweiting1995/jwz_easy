package v1

import "github.com/gogf/gf/v2/frame/g"

type LoginReq struct {
	g.Meta   `path:"/login" method:"post" tags:"User" summary:"user login"`
	Account  string `v:"required"`
	Password string `v:"required"`
}

type LoginRes struct {
	Token  string `json:"token"`  // 登录token
	Expire int64  `json:"expire"` // 过期时间
}
