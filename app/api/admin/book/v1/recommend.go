package v1

import "github.com/gogf/gf/v2/frame/g"

type RecommendReq struct {
	g.Meta   `path:"/recommend" method:"get" tags:"Admin,Recommend" summary:"推荐列表"`
	Page     int `p:"pageNum" v:"required"`
	PageSize int `p:"pageSize" v:"required|max:100"`
}

type RecommendRes struct {
	g.Meta `mime:"application/json"`
	List   []Recommend `json:"list"`
	Count  int         `json:"total"`
}

type Recommend struct {
	ID     uint `json:"id"`
	Book   Book `json:"book"`
	Weight uint `json:"weight"`
}

type RecommendCreateReq struct {
	g.Meta `path:"/recommend" method:"post" tags:"Admin,Recommend" summary:"新增推荐数据"`
	BookId uint `json:"book_id"`
	Weight uint `json:"weight"`
}

type RecommendCreateRes struct {
	g.Meta `mime:"application/json"`
}

type RecommendUpdateReq struct {
	g.Meta `path:"/recommend/:id" method:"put" tags:"Admin,Recommend" summary:"更新推荐数据"`
	ID     uint `json:"id"`
	BookId uint `json:"book_id"`
	Weight uint `json:"weight"`
}

type RecommendUpdateRes struct {
	g.Meta `mime:"application/json"`
}

type RecommendDelReq struct {
	g.Meta `path:"/recommend" method:"delete" tags:"Admin,Recommend" summary:"删除推荐数据"`
	IDs    []uint `p:"ids" v:"required"`
}

type RecommendDelRes struct {
	g.Meta `mime:"application/json"`
}
