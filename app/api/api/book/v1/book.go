package v1

import "github.com/gogf/gf/v2/frame/g"

type BookListReq struct {
	g.Meta `path:"/book" tags:"Book" method:"get" summary:"get book list"`
}

type BookListRes struct {
	g.Meta `mime:"application/json"`
}

type BookDetailReq struct {
	g.Meta `path:"/detail/:id" tags:"Book" method:"get" summary:"get book detail"`
}

type BookDetailRes struct {
	g.Meta `mime:"application/json"`
}
