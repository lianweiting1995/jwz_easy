package v1

import (
	"github.com/gogf/gf/v2/frame/g"
	"time"
)

type BookListReq struct {
	g.Meta     `path:"/api/v1/book" tags:"Book" method:"get" summary:"get book list"`
	CategoryId int
	Keyword    string
	Page       int
}

type BookListRes struct {
	g.Meta     `mime:"application/json"`
	ID         uint `json:"id"`
	Title      string
	Desc       string
	Icon       string
	Author     string
	LastUpdate time.Time `json:"last_update"`
}

type BookDetailReq struct {
	g.Meta `path:"/api/v1/book/:id" tags:"Book" method:"get" summary:"get book detail"`
}

type BookDetailRes struct {
	g.Meta `mime:"application/json"`
	ID     uint `json:"id"`
	Title  string
	Desc   string
	Icon   string
	Author string
}

type Source struct {
	Url string
}
