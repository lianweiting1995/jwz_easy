package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

type CategoryListReq struct {
	g.Meta `path:"/api/v1/category" method:"get" tags:"Category" summary:"get category list"`
}

type CategoryListRes struct {
	g.Meta `mime:"application/json"`
	Items  []Category `json:"items"`
}

type Category struct {
	ID       uint            `json:"id"`
	Name     string          `json:"name"`
	Icon     string          `json:"icon"`
	Children []CategoryChild `json:"children"`
}

type CategoryChild struct {
	ID        uint   `json:"id"`
	Name      string `json:"name"`
	Icon      string `json:"icon"`
	BookCount int    `json:"book_count"`
}
