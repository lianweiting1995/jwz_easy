package v1

import "github.com/gogf/gf/v2/frame/g"

type DirectoryReq struct {
	g.Meta   `path:"/book/directory/:source_id" tags:"Book" method:"get" summary:"get book directory"`
	SourceId string `p:"source_id" v:"required"`
}

type DirectoryRes struct {
	g.Meta      `mime:"application/json"`
	Items       []BookChapter `json:"items"`
	LastUpdated string        `json:"last_updated"`
}

type BookChapter struct {
	Name  string `json:"name"`
	Index int    `json:"index"`
}
