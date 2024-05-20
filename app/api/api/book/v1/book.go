package v1

import (
	"time"

	"github.com/gogf/gf/v2/frame/g"
)

type BookListReq struct {
	g.Meta     `path:"/book" tags:"Book" method:"get" summary:"get book list"`
	CategoryId int
	TagId      int
	Keyword    string `p:"keyword"`
	LastId     int    `p:"last_id" v:"required#input id"`
	PageSize   int    `p:"page_size" v:"required|between:1,20#input limit|overwrite number"`
	Page       int    `v:"required|min:1#page is empty|invalid page"`
}

type BookListRes struct {
	g.Meta `mime:"application/json"`
	Items  []BookListDetail `p:"items"`
	Total  int
}

type BookListDetail struct {
	ID     uint `json:"id"`
	Title  string
	Desc   string
	Icon   string
	Author string
	Tags   []BookTag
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
	ID     uint `p:"id"`
}

type BookDetailRes struct {
	g.Meta              `mime:"application/json"`
	ID                  uint `p:"id"`
	Title               string
	Desc                string
	Icon                string
	Author              string
	IsCollect           bool      `p:"is_collect"` // 是否收藏
	Sources             []Source  // 阅读源
	LastReadSourceId    uint      `p:"last_read_source_id"` // 上一份阅读源ID
	LastIndex           uint      `p:"last_index"`          // 上一个阅读位置
	LastReadTime        time.Time `p:"last_read_time"`      // 上一次阅读的时间
	AuthorId            uint      `p:"author_id"`
	LastUpdate          time.Time `p:"last_update"`
	Chapters            []Chapter
	FirstChapterContent []string `p:"first_chapter_content"` // 第一章
}

type Chapter struct {
	Url   string
	Name  string
	Index int
}

type Source struct {
	Id          uint
	Url         string
	WebName     string
	LastChapter string
	Rule        string
	CustomRule  string
}
