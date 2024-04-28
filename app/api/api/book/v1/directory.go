package v1

import "github.com/gogf/gf/v2/frame/g"

type DirectoryReq struct {
	g.Meta    `path:"/book/directory" tags:"Book" method:"get" summary:"get book directory"`
	SourceUrl string
	BookId    uint `p:"book_id"`
}

type DirectoryRes struct {
}
