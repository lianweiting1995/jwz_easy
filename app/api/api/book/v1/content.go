package v1

import "github.com/gogf/gf/v2/frame/g"

type ContentReq struct {
	g.Meta       `path:"/book/content" tags:"Book" method:"get" summary:"get book content"`
	SourceUrl    string `p:"source_url" v:"required#source url is required"`
	BookSourceId string `p:"book_source_id" v:"required#source id is required"`
	BookId       string `p:"book_id" v:"required#book id is required"`
}

type ContentRes struct {
	g.Meta      `mime:"application/json"`
	Content     []byte      `json:"content"`
	NextChapter NextChapter `json:"next_chapter"`
	Analysis    Analysis    `json:"analysis"`
}

type NextChapter struct {
	BookId       uint `json:"book_id"`
	BookSourceId uint `json:"book_source_id"`
}

type Analysis struct {
	Count uint `json:"count"` // 总计章节
	Index uint `json:"index"` // 当前的章节
}

type ContentSaveReq struct {
	g.Meta  `path:"/book/content" tags:"Book" method:"put" summary:"save book content"`
	Content []byte // 提交内容：用户ID，用户IP，书籍ID，采集
}

type ContentSaveRes struct {
}
