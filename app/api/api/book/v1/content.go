package v1

import "github.com/gogf/gf/v2/frame/g"

type ContentReq struct {
	g.Meta       `path:"/book/content" tags:"Book" method:"get" summary:"get book content"`
	SourceUrl    string `p:"source_url" v:"required#source url is required"`
	BookSourceId uint   `p:"book_source_id" v:"required#source id is required"`
	BookId       uint   `p:"book_id" v:"required#book id is required"`
}

type ContentRes struct {
	g.Meta      `mime:"application/json"`
	Content     []byte
	NextChapter NextChapter
	Analysis    Analysis
}

type NextChapter struct {
	BookId       uint
	BookSourceId uint
}

type Analysis struct {
	Count uint // 总计章节
	Index uint // 当前的章节
}

type ContentSaveReq struct {
	g.Meta  `path:"/book/content" tags:"Book" method:"put" summary:"save book content"`
	Content []byte // 提交内容：用户ID，用户IP，书籍ID，采集
}

type ContentSaveRes struct {
}
