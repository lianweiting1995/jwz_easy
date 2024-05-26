package v1

import "github.com/gogf/gf/v2/frame/g"

type CategoryReq struct {
	g.Meta `path:"/category" tags:"Category" method:"get" summary:"get category list"`
}

type CategoryRes struct {
	g.Meta `mime:"application/json"`
	Items  []Item `json:"items"`
}

type Item struct {
	Id       uint        `json:"id"`
	Number   uint        `json:"number"`
	Icon     string      `json:"icon"`
	Name     string      `json:"name"`
	Children []ItemChild `json:"children"`
}

type ItemChild struct {
	Id     uint   `json:"id"`
	Number uint   `json:"number"`
	Icon   string `json:"icon"`
	Name   string `json:"name"`
}
