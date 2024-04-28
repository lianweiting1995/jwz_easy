package v1

import "github.com/gogf/gf/v2/frame/g"

type UserReadHistoryReq struct {
	g.Meta `path:"/user/read-history" tags:"User" method:"put" summary:"user read history"`
}

type UserReadHistoryRes struct {
}
