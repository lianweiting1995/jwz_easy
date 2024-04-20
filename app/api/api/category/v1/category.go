package v1

import "github.com/gogf/gf/v2/frame/g"

type CategoryReq struct {
	g.Meta `path:"/category" tags:"Category" method:"get" summary:"get category list"`
}

type CategoryRes struct {
	g.Meta `mime:"application/json"`
	Items  []Item
}

type Item struct {
	Number int
	Icon   string
	Name   string
}
