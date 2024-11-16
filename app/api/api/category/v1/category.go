package v1

import "github.com/gogf/gf/v2/frame/g"

type CategoryReq struct {
	g.Meta `path:"/category" tags:"Category" method:"get" summary:"get category list"`
	Sex    int `p:"sex" v:"required|in:1,2"`
}

type CategoryRes struct {
	g.Meta `mime:"application/json"`
	Items  []Item `json:"items"`
}

type Item struct {
	Id        uint   `json:"id"`
	Name      string `json:"name"`
	BookCount int    `json:"book_count"`
	Tags      []Tag  `json:"tags"`
}

type Tag struct {
	Id uint `json:"id"`
	//Icon string `json:"icon"`
	Name      string `json:"name"`
	BookCount int    `json:"book_count"`
}
