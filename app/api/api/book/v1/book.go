package v1

import (
	"time"

	"github.com/gogf/gf/v2/frame/g"
)

type BookListReq struct {
	g.Meta     `path:"/book" tags:"Book" method:"get" summary:"get book list"`
	CategoryId int
	TagId      int
	AuthorId   int    `p:"author_id"`
	Keyword    string `p:"keyword"`
	LastId     int    `p:"last_id" v:"required#input id"`
	PageSize   int    `p:"page_size" v:"required|between:1,20#input limit|overwrite number"`
	Page       int    `v:"required|min:1#page is empty|invalid page"`
}

type BookListRes struct {
	g.Meta `mime:"application/json"`
	Items  []BookListDetail `json:"items"`
	Total  int
}

type BookListDetail struct {
	ID     string         `json:"id"`
	Title  string         `json:"title"`
	Desc   string         `json:"desc"`
	Icon   string         `json:"icon"`
	Author string         `json:"author"`
	Tags   []BookTag      `json:"tags"`
	Cates  []BookCategory `json:"cates"`
}

type BookCategory struct {
	ID   uint   `p:"id"`
	Name string `p:"name"`
}

type BookTag struct {
	ID   uint   `p:"id"`
	Name string `p:"name"`
}

type BookDetailReq struct {
	g.Meta `path:"/book/:id" tags:"Book" method:"get" summary:"get book detail"`
	ID     string `p:"id"`
}

type BookDetailRes struct {
	g.Meta              `mime:"application/json"`
	ID                  string    `p:"id"`
	Title               string    `p:"title"`
	Desc                string    `p:"desc"`
	Icon                string    `p:"icon"`
	Author              string    `p:"author"`
	IsCollect           bool      `p:"is_collect"`          // 是否收藏
	Sources             []Source  `p:"sources"`             // 阅读源
	LastReadSourceId    uint      `p:"last_read_source_id"` // 上一份阅读源ID
	LastIndex           uint      `p:"last_index"`          // 上一个阅读位置
	LastReadTime        time.Time `p:"last_read_time"`      // 上一次阅读的时间
	AuthorId            uint      `p:"author_id"`
	LastUpdate          time.Time `p:"last_update"`
	Chapters            []Chapter
	FirstChapterContent []string `p:"first_chapter_content"` // 第一章
}

type Chapter struct {
	Url   string `p:"url"`
	Name  string `p:"name"`
	Index int    `p:"index"`
}

type Source struct {
	Id          uint   `p:"id"`
	Url         string `p:"url"`
	WebName     string `p:"web_name"`
	LastChapter string `p:"last_chapter"`
	Rule        string `p:"rule"`
	CustomRule  string `p:"custom_rule"`
}

type RecommendBookListReq struct {
	g.Meta   `path:"/book/recommend" tags:"Book" method:"get" summary:"get recommend book list"`
	LastId   int `p:"last_id" v:"required#input id"`
	PageSize int `p:"page_size" v:"required|between:1,20#input limit|overwrite number"`
	Page     int `v:"required|min:1#page is empty|invalid page"`
}

type RecommendBookListRes struct {
	g.Meta `mime:"application/json"`
	Items  []BookListDetail `json:"items"`
	Total  int
}

type NewBookListReq struct {
	g.Meta   `path:"/book/new" tags:"Book" method:"get" summary:"get new book list"`
	LastId   int `p:"last_id" v:"required#input id"`
	PageSize int `p:"page_size" v:"required|between:1,20#input limit|overwrite number"`
	Page     int `v:"required|min:1#page is empty|invalid page"`
}

type NewBookListRes struct {
	g.Meta `mime:"application/json"`
	Items  []BookListDetail `json:"items"`
	Total  int
}

type FinishBookListReq struct {
	g.Meta   `path:"/book/finish" tags:"Book" method:"get" summary:"get finish book list"`
	LastId   int `p:"last_id" v:"required#input id"`
	PageSize int `p:"page_size" v:"required|between:1,20#input limit|overwrite number"`
	Page     int `v:"required|min:1#page is empty|invalid page"`
}

type FinishBookListRes struct {
	g.Meta `mime:"application/json"`
	Items  []BookListDetail `json:"items"`
	Total  int
}

type RankListReq struct {
	g.Meta   `path:"/rank/:type" tags:"rank" method:"get" summary:"get book rank list"`
	Type     string `v:"required"`
	PageSize int    `p:"page_size" v:"required|between:1,20#input limit|overwrite number"`
	Page     int    `v:"required|min:1#page is empty|invalid page"`
}

type RankListRes struct {
	g.Meta `mime:"application/json"`
	Items  []BookListDetail `json:"items"`
	Total  int
}
