package v1

import "github.com/gogf/gf/v2/frame/g"

type ContentReq struct {
	g.Meta    `path:"/book/content" tags:"Book" method:"get" summary:"get book content"`
	SourceUrl string `p:"source_url" v:"required#source url is required"`
}

type ContentRes struct {
	Url    string
	BookId uint
}

type ContentSaveReq struct {
	g.Meta  `path:"/book/content" tags:"Book" method:"put" summary:"save book content"`
	Content []byte // 提交内容：用户ID，用户IP，书籍ID，采集
}

type ContentSaveRes struct {
}
