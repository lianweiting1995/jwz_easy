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
	Id       uint
	Number   uint
	Icon     string
	Name     string
	Children []ItemChild
}

type ItemChild struct {
	Id     uint
	Number uint
	Icon   string
	Name   string
}
