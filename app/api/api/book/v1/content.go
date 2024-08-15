package v1

import "github.com/gogf/gf/v2/frame/g"

type ContentReq struct {
	g.Meta       `path:"/book/content/:book_id/:book_source_id" tags:"Book" method:"get" summary:"get book content"`
	BookSourceId string `p:"book_source_id" v:"required#source id is required"`
	Index        int    `v:"required#index is required"`
	BookId       string `p:"book_id"`
	IsForce      int    `p:"is_force"`
}

type ContentRes struct {
	g.Meta      `mime:"application/json"`
	Name        string   `json:"name"`
	Content     []string `json:"content"`
	LastChapter *Chapter `json:"last_chapter"`
	NextChapter *Chapter `json:"next_chapter"`
	Analysis    Analysis `json:"analysis"`
	BookId      string   `json:"book_id"`
}

type Analysis struct {
	Count int `json:"count"` // 总计章节
	Index int `json:"index"` // 当前的章节
}

type ContentSaveReq struct {
	g.Meta  `path:"/book/content" tags:"Book" method:"put" summary:"save book content"`
	Content []byte // 提交内容：用户ID，用户IP，书籍ID，采集
}

type ContentSaveRes struct {
}
