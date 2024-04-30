package v1

import (
	"time"

	"github.com/gogf/gf/v2/frame/g"
)

type BookListReq struct {
	g.Meta     `path:"/book" tags:"Book" method:"get" summary:"get book list"`
	CategoryId int
	TagId      int
	Keyword    string
	LastId     int `p:"last_id" v:"required#input id"`
	PageSize   int `p:"page_size" v:"required|between:1,20#input limit|overwrite number"`
	Page       int `v:"required|min:1#page is empty|invalid page"`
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
	g.Meta      `mime:"application/json"`
	ID          uint `p:"id"`
	Title       string
	Desc        string
	Icon        string
	Author      string
	Sources     []Source
	AuthorId    uint      `p:"author_id"`
	LastUpdate  time.Time `p:"last_update"`
	LastChapter string    `p:"last_chapter"`
}

type Source struct {
	Id          uint
	Url         string
	WebName     string
	LastChapter string
	Rule        Rule
}

type Rule struct {
	Encoded    string `json:"encoded"`
	ChapterUrl struct {
		Rule    string `json:"rule"`
		Replace string `json:"replace"`
	} `json:"chapter_url"`
	ChapterVip struct {
		Rule string `json:"rule"`
	} `json:"chapter_vip"`
	ChapterName struct {
		Rule    string `json:"rule"`
		Replace string `json:"replace"`
	} `json:"chapter_name"`
	ChapterPage struct {
		Rule    string `json:"rule"`
		Replace string `json:"replace"`
	} `json:"chapter_page"`
	ChapterText struct {
		Rule    string `json:"rule"`
		Replace string `json:"replace"`
	} `json:"chapter_text"`
	ChapterPageBeat struct {
		Rule    string `json:"rule"`
		Replace string `json:"replace"`
	} `json:"chapter_page_beat"`
}
