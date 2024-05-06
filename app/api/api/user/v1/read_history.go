package v1

import "github.com/gogf/gf/v2/frame/g"

type UserReadHistoryReq struct {
	g.Meta `path:"/user/read-history" tags:"User" method:"put" summary:"push user read history"`
	BookId uint `p:"book_id" v:"required"`
	Index  uint `v:"required"`
}

type UserReadHistoryRes struct {
}

type GetReadHistoryReq struct {
	g.Meta `path:"/user/read-history" tags:"User" method:"get" summary:"get user read history"`
	Page   uint
	Date   string // 具体日期
}

type GetReadHistoryRes struct {
}
