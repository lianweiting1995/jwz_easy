package v1

import "github.com/gogf/gf/v2/frame/g"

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
	g.Meta `path:"/book/source/:book_id" tags:"Admin,BookSource" method:"put" summary:"创建书籍源"`
	BookId int `json:"book_id"`
}

type BookSourceCreateRes struct {
	g.Meta `mime:"application/json"`
}

type BookSourceUpdateReq struct {
	g.Meta   `path:"/book/source/:book_id/:id" tags:"Admin,BookSource" method:"put" summary:"更新书籍源"`
	BookId   int `json:"book_id"`
	SourceId int `json:"source_id"`
}

type BookSourceUpdateRes struct {
	g.Meta `mime:"application/json"`
}
