package v1

import "github.com/gogf/gf/v2/frame/g"

type BookDownloadReq struct {
	g.Meta `path:"/book/download/:book_id" tags:"Admin,BookDownload" method:"get" summary:"下载的书籍列表"`
	BookId int `p:"book_id"`
}

type BookDownloadRes struct {
	g.Meta   `mime:"application/json"`
	Chapters []Chapter `json:"chapters"`
}

type Chapter struct {
	Name  string `json:"name" description:"章节名"`
	Index int    `json:"index" description:"索引值"`
	Path  string `json:"path" description:"路径"`
}

type BookDownloadDelReq struct {
	g.Meta  `path:"/book/download/:book_id" tags:"Admin,BookDownload" method:"delete" summary:"清空下载的书籍章节"`
	BookId  uint   `p:"book_id" description:"书籍ID"`
	BookIds []uint `p:"book_ids" description:"批量处理书籍ID"`
}

type BookDownloadDelRes struct {
	g.Meta `mime:"application/json"`
}

type BookDownloadChapterReq struct {
	g.Meta `path:"/book/download/:book_id/chapter/:index" tags:"Admin,BookDownload" method:"get" summary:"下载的书籍章节详情"`
	BookId uint `p:"book_id"`
	Index  int  `p:"index"`
}

type BookDownloadChapterRes struct {
	g.Meta  `mime:"application/json"`
	Content string `json:"content"`
}

type BookDownloadChapterDelReq struct {
	g.Meta `path:"/book/download/:book_id/chapter/:index" tags:"Admin,BookDownload" method:"delete" summary:"删除下载的书籍章节"`
	BookId uint `p:"book_id"`
	Index  int  `p:"index"`
}

type BookDownloadChapterDelRes struct {
	g.Meta `mime:"application/json"`
}

type BookDownloadChapterCreateReq struct {
	g.Meta      `path:"/book/download/:book_id/chapter" tags:"Admin,BookDownload" method:"post" summary:"新增下载的书籍章节"`
	BookId      int    `p:"book_id"`
	Index       int    `p:"index"`
	Content     string `p:"content"`
	ChapterName string `p:"name"`
}

type BookDownloadChapterCreateRes struct {
	g.Meta `mime:"application/json"`
}

type BookDownloadChapterSaveReq struct {
	g.Meta  `path:"/book/download/:book_id/chapter/:index" tags:"Admin,BookDownload" method:"put" summary:"更新下载的书籍章节"`
	BookId  int    `p:"book_id"`
	Index   int    `p:"index"`
	Content string `p:"content"`
}

type BookDownloadChapterSaveRes struct {
	g.Meta `mime:"application/json"`
}

type BookDownloadAllReq struct {
	g.Meta  `path:"/book/download/all" tags:"Admin,BookDownload" method:"post" summary:"下载书籍的所有章节"`
	BookIds []int `p:"book_id" v:"required" description:"书籍ID"`
}

type BookDownloadAllRes struct {
}
