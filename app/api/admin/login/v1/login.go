package v1

import "github.com/gogf/gf/v2/frame/g"

type LoginReq struct {
	g.Meta   `path:"/login" method:"post" tags:"Admin,System" summary:"用户登录"`
	UserName string `p:"username" v:"required"`
	Password string `p:"password" v:"required"`
}

type LoginRes struct {
	Token string `json:"access_token"`
}
