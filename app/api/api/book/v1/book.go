package v1

import "github.com/gogf/gf/v2/frame/g"

type BookListReq struct {
	g.Meta `path:"/api/v1/book" tags:"Book" method:"get" summary:"get book list"`
}

type BookListRes struct {
	g.Meta `mime:"application/json"`
	Msg    string
}

type BookDetailReq struct {
	g.Meta `path:"/api/v1/book/:id" tags:"Book" method:"get" summary:"get book detail"`
}

type BookDetailRes struct {
	g.Meta `mime:"application/json"`
}
