package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

type SearchRecommendReq struct {
	g.Meta         `path:"/search/recommend" tags:"BookRecommend" method:"get" summary:"search recommend"`
	SearchKeyWords []string
}

type SearchRecommendRes struct {
	g.Meta   `mine:"application/json"`
	Tags     []BookTag
	Keywords []string
	Authors  []Author
	History  []string
}

type Author struct {
	Id   int
	Name string
}
