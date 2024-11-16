package v1

import "github.com/gogf/gf/v2/frame/g"

type TagsReq struct {
	g.Meta `path:"/tags" tags:"Api,Tag" method:"get" summary:"标签"`
	Sex    int `p:"sex" v:"required|in:1,2"`
}

type TagsRes []Tag

type Tag struct {
	Name      string `json:"name"`
	ID        uint   `json:"id"`
	BookCount int    `json:"book_count"`
}
