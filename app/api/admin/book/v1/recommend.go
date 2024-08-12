package v1

import "github.com/gogf/gf/v2/frame/g"

type RecommendReq struct {
	g.Meta `path:"/recommend" method:"get" tags:"Admin,Recommend" summary:"推荐列表"`
}

type RecommendRes struct {
	g.Meta `mime:"application/json"`
}

type RecommendCreateReq struct {
	g.Meta `path:"/recommend" method:"put" tags:"Admin,Recommend" summary:"新增推荐数据"`
}

type RecommendCreateRes struct {
	g.Meta `mime:"application/json"`
}

type RecommendUpdateReq struct {
	g.Meta `path:"/recommend/:id" method:"post" tags:"Admin,Recommend" summary:"更新推荐数据"`
}

type RecommendUpdateRes struct {
	g.Meta `mime:"application/json"`
}

type RecommendDelReq struct {
	g.Meta `path:"/recommend/:id" method:"delete" tags:"Admin,Recommend" summary:"删除推荐数据"`
}

type RecommendDelRes struct {
	g.Meta `mime:"application/json"`
}
