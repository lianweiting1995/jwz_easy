package v1

import "github.com/gogf/gf/v2/frame/g"

type InfoReq struct {
	g.Meta `path:"/info" method:"get" tags:"Admin,system,info" summary:"用户信息"`
}

type InfoRes struct {
	UserName string `json:"username"`
}
