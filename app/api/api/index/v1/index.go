package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

type BookListReq struct {
	g.Meta `path:"/index/book/:type" tags:"Index" method:"get" summary:"index book list"`
	Type   string
}

type BookListRes struct {
	g.Meta `mime:"application/json"`
	Items  []Book
}

type Book struct {
	Id          uint       `p:"id"`
	Author      string     `p:"author"`
	Title       string     `p:"title"`
	Cover       string     `p:"cover"`
	Description string     `p:"description"`
	Tags        []BookTag  `p:"tags"`
	Cates       []BookCate `p:"cates"`
	IsFinish    bool       `p:"is_finish"`
}

type BookCate struct {
	ID   uint   `p:"id"`
	Name string `p:"name"`
}

type BookTag struct {
	Id   uint   `p:"id"`
	Name string `p:"name"`
}
