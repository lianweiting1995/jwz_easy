package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

type BookListReq struct {
	g.Meta       `path:"/book" tags:"Book" method:"get" summary:"get book list"`
	CategoryId   int
	TagId        int
	AuthorId     int    `p:"author_id"`
	Keyword      string `p:"keyword"`
	FilterType   int    `p:"filter_type"` // 检索方式
	Limit        int    `p:"limit" v:"required|between:1,60#input limit|overwrite number"`
	Ids          string `p:"ids"`
	LastUpdateAt string `p:"last_update_at"`
	Sex          int    `p:"sex" v:"in:1,2"`
}

type BookListRes struct {
	g.Meta `mime:"application/json"`
	Items  []BookListDetail `json:"items"`
	Total  int              `json:"total"`
}

type BookListDetail struct {
	ID           string         `json:"id"`
	Title        string         `json:"title"`
	Desc         string         `json:"desc"`
	Icon         string         `json:"icon"`
	Author       string         `json:"author"`
	AddAt        string         `json:"add_at"`
	LastUpdateAt string         `json:"last_update_at"`
	Tags         []BookTag      `json:"tags"`
	Cates        []BookCategory `json:"cates"`
}

type BookCategory struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}

type BookTag struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}

type BookDetailReq struct {
	g.Meta `path:"/book/:id" tags:"Book" method:"get" summary:"get book detail"`
	ID     string `p:"id"`
}

type BookDetailRes struct {
	g.Meta           `mime:"application/json"`
	ID               string   `json:"id"`
	Title            string   `json:"title"`
	Desc             string   `json:"desc"`
	Icon             string   `json:"icon"`
	Author           string   `json:"author"`
	IsCollect        bool     `json:"is_collect"`          // 是否收藏
	Sources          []Source `json:"sources"`             // 阅读源
	Status           int      `json:"status"`              // 书籍状态
	LastReadSourceId string   `json:"last_read_source_id"` // 上一份阅读源ID
	LastIndex        uint     `json:"last_index"`          // 上一个阅读位置
	LastReadTime     string   `json:"last_read_time"`      // 上一次阅读的时间
	AuthorId         uint     `json:"author_id"`
	LastUpdate       string   `json:"last_update"`
}

type Chapter struct {
	SourceId string `json:"source_id"`
	Name     string `json:"name"`
	Index    int    `json:"index"`
}

type Source struct {
	Id string `json:"id"`
	// WebName string `json:"web_name"`
}

type SourcesReq struct {
	g.Meta `path:"/book/:book_id/sources" tags:"Book" method:"get" summary:"get book sources"`
	BookId string `p:"book_id"`
}

type SourcesRes []Source

type UpdateBookListReq struct {
	g.Meta       `path:"/book/update" tags:"Book" method:"get" summary:"get update book list"`
	LastUpdateAt string `p:"last_update_at"`
	Limit        int    `p:"limit" v:"required|between:1,60#input limit|overwrite number"`
	Sex          int    `p:"sex" v:"in:1,2"`
}

type UpdateBookListRes struct {
	g.Meta `mime:"application/json"`
	Items  []BookListDetail `json:"items"`
	Total  int              `json:"total"`
}

type RecommendBookListReq struct {
	g.Meta       `path:"/book/recommend" tags:"Book" method:"get" summary:"get recommend book list"`
	Limit        int    `p:"limit" v:"required|between:1,60#input limit|overwrite number"`
	LastUpdateAt string `p:"last_update_at"`
	Sex          int    `p:"sex" v:"in:1,2"`
}

type RecommendBookListRes struct {
	g.Meta `mime:"application/json"`
	Items  []BookListDetail `json:"items"`
	Total  int              `json:"total"`
}

type NewBookListReq struct {
	g.Meta `path:"/book/new" tags:"Book" method:"get" summary:"get new book list"`
	LastId string `p:"last_id"`
	AddAt  string `p:"add_at"`
	Limit  int    `p:"limit" v:"required|between:1,60#input limit|overwrite number"`
	Sex    int    `p:"sex" v:"in:1,2"`
}

type NewBookListRes struct {
	g.Meta `mime:"application/json"`
	Items  []BookListDetail `json:"items"`
	Total  int              `json:"total"`
}

type FinishBookListReq struct {
	g.Meta       `path:"/book/finish" tags:"Book" method:"get" summary:"get finish book list"`
	LastUpdateAt string `p:"last_update_at"`
	Limit        int    `p:"limit" v:"required|between:1,60#input limit|overwrite number"`
	Sex          int    `p:"sex" v:"in:1,2"`
}

type FinishBookListRes struct {
	g.Meta `mime:"application/json"`
	Items  []BookListDetail `json:"items"`
	Total  int              `json:"total"`
}

type RankListReq struct {
	g.Meta   `path:"/rank/:type" tags:"Rank" method:"get" summary:"get book rank list"`
	Type     string `v:"required"`
	PageSize int    `p:"page_size" v:"required|between:1,60#input limit|overwrite number"`
	Page     int    `v:"required|min:1#page is empty|invalid page"`
	Sex      int    `p:"sex" v:"in:1,2"`
}

type RankListRes struct {
	g.Meta `mime:"application/json"`
	Items  []BookListDetail `json:"items"`
	Total  int              `json:"total"`
}

type BookUpdateReq struct {
	g.Meta       `path:"/book/:book_id" tags:"Book" method:"put" summary:"update book info"`
	BookId       string `v:"required"`
	BookSourceId string `v:"required"`
}

type BookUpdateRes struct {
	g.Meta `mime:"application/json"`
}

type AlterSourceReq struct {
	g.Meta   `path:"/book/alter-source/:book_id" tags:"Book" method:"post" summary:"alter current use source"`
	BookId   string `p:"book_id" v:"required"`
	SourceId string `p:"source_id" v:"required"`
}

type AlterSourceRes struct {
	g.Meta   `mime:"application/json"`
	SourceId string `json:"source_id"`
}
