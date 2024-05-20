package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

type BookListReq struct {
	g.Meta `path:"/index/book/:type" tags:"Index" method:"get" summary:"index book list"`
	Type   string
}

type BookListRes struct {
	Items []Book
}

type Book struct {
}
