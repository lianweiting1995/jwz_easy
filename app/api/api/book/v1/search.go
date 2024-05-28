package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

type SearchRecommendReq struct {
	g.Meta `path:"/search/recommend" method:"get" summary:"search recommend"`
}

type SearchRecommendRes struct {
	g.Meta   `mine:"application/json"`
	Tags     []BookTag
	Keywords []string
	Authors  []Author
}

type Author struct {
	Id   int
	Name string
}
