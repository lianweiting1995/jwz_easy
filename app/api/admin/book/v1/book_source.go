package v1

import (
	"github.com/gogf/gf/v2/frame/g"
	v1 "jwz_easy/app/api/admin/collect_web/v1"
)

type BookSourceReq struct {
	g.Meta `path:"/book/source/:book_id" tags:"Admin,BookSource" method:"get" summary:"书籍源列表"`
	BookId int `json:"book_id"`
}

type BookSourceRes struct {
	g.Meta `mime:"application/json"`
	List   []BookSourceInfo
}

type BookSourceInfo struct {
	ID           uint   `json:"id"`
	Url          string `json:"url"`
	WebName      string `json:"web_name"`
	Weight       int    `json:"weight"`
	LastUpdateAt int    `json:"last_update_at"`
}

type BookSourceDetailReq struct {
	g.Meta   `path:"/book/source/:book_id/:id" tags:"Admin,BookSource" method:"get" summary:"书籍源详情"`
	BookId   int `json:"book_id"`
	SourceId int `json:"source_id"`
}

type BookSourceDetailRes struct {
	g.Meta `mime:"application/json"`
}

type BookSourceDeleteReq struct {
	g.Meta   `path:"/book/source/:book_id/:id" tags:"Admin,BookSource" method:"delete" summary:"删除书籍源"`
	BookId   int `json:"book_id"`
	SourceId int `json:"source_id"`
}

type BookSourceDeleteRes struct {
	g.Meta `mime:"application/json"`
}

type BookSourceCreateReq struct {
	g.Meta `path:"/book/source/:book_id" tags:"Admin,BookSource" method:"post" summary:"创建书籍源"`
	BookId int `json:"book_id"`
}

type BookSourceCreateRes struct {
	g.Meta `mime:"application/json"`
}

type BookSourceUpdateReq struct {
	g.Meta   `path:"/book/source/:book_id/:id" tags:"Admin,BookSource" method:"post" summary:"更新书籍源"`
	BookId   int `json:"book_id"`
	SourceId int `json:"source_id"`
}

type BookSourceUpdateRes struct {
	g.Meta `mime:"application/json"`
}

type BookSourceChaptersReq struct {
	g.Meta     `path:"/book/source/:id/chapters" tags:"Admin,BookSource" method:"get" summary:"章节列表"`
	SourceId   uint          `p:"id" description:"源ID"`
	Rule       v1.Rule       `p:"rule" description:"规则"`
	CustomRule v1.CustomRule `p:"custom_curl" description:"解析后的规则"`
}

type BookSourceChaptersRes struct {
	g.Meta   `mime:"application/json"`
	Chapters []SourceChapter `json:"chapters" description:"章节列表"`
	Source   string          `json:"source" description:"源数据"`
}

type SourceChapter struct {
	Link  string `json:"link" description:"请求链接"`
	Name  string `json:"name" description:"章节名称"`
	Index int    `json:"index" description:"索引"`
}

type BookSourceChapterContentReq struct {
	g.Meta     `path:"/book/source/:id/chapter/content" tags:"Admin,BookSource" method:"get" summary:"章节详情"`
	SourceId   uint          `p:"id" description:"源ID"`
	Rule       v1.Rule       `p:"rule" description:"规则"`
	CustomRule v1.CustomRule `p:"custom_curl" description:"解析后的规则"`
}

type BookSourceChapterContentRes struct {
	g.Meta  `mime:"application/json"`
	Content []string `json:"content" description:"解析后的章节详情"`
	Source  string   `json:"source" description:"源数据"`
}
