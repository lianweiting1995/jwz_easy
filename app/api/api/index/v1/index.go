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
	Id          uint
	Author      string
	Title       string
	Cover       string
	Description string
	Tags        []BookTag
	Cates       []BookCate
	IsFinish    bool
}

type BookCate struct {
	ID   uint
	Name string
}

type BookTag struct {
	Id   uint
	Name string
}
