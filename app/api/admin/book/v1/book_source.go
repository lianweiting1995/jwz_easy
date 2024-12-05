package v1

import (
	"jwz_easy/app/api/internal/model"

	"github.com/gogf/gf/v2/frame/g"
)

type BookSourceDetailReq struct {
	g.Meta `path:"/book/source/:id" tags:"Admin,BookSource" method:"get" summary:"源站详情"`
	ID     int `json:"id"`
}

type BookSourceDetailRes struct {
	ID             uint   `json:"id"`
	BookId         uint   `json:"book_id"`
	CollectWebName string `json:"collect_web_name"`
	CollectWebId   uint   `json:"collect_web_id"`
	Url            string `json:"url"`
	LastIndex      int    `json:"last_index"`
	Weight         int    `json:"weight"`
	LastCollectAt  string `json:"last_collect_at"`
	UpdatedAt      string `json:"updated_at"`
	CreatedAt      string `json:"created_at"`
}

type RequestSourceReq struct {
	g.Meta  `path:"/book/source/:id/chapter" tags:"Admin,BookSource" method:"get" summary:"源站章节列表"`
	ID      int `json:"id"`
	IsForce int `json:"is_force" description:"是否强制请求"`
}

type RequestSourceRes struct {
	LastUpdate string           `json:"last_update"`
	Chapter    []*SourceChapter `json:"chapter"`
}

type SourceChapter struct {
	model.Chapter
	IsDownload bool            `json:"is_download"`
	Children   []SourceChapter `json:"children"` // 下级章节
}

type UpdateBookSourceChaptersReq struct {
	g.Meta  `path:"/book/source/:id/chapter" tags:"Admin,BookSource" method:"put" summary:"源站章节更新"`
	ID      int             `json:"id"`
	Chapter []model.Chapter `json:"chapter"`
}

type UpdateBookSourceChaptersRes struct {
}

type BookSourceDelReq struct {
	g.Meta `path:"/book/source/:id" tags:"Admin,BookSource" method:"delete" summary:"删除源"`
	ID     int `json:"id"`
}
type BookSourceDelRes struct {
}

type BookSourceCreateReq struct {
	g.Meta       `path:"/book/source" tags:"Admin,BookSource" method:"post" summary:"创建源"`
	BookId       int    `json:"book_id" v:"required"`
	CollectWebId int    `json:"collect_web_id" v:"required"`
	Url          string `json:"url" v:"required"`
	LastIndex    int    `json:"last_index"`
	Weight       int    `json:"weight"`
}

type BookSourceCreateRes struct {
}

type BookSourceSaveReq struct {
	g.Meta    `path:"/book/source/:id" tags:"Admin,BookSource" method:"put" summary:"更新源"`
	ID        int    `json:"id"`
	BookId    int    `json:"book_id" v:"required"`
	Url       string `json:"url" v:"required"`
	LastIndex int    `json:"last_index"`
	Weight    int    `json:"weight"`
}

type BookSourceSaveRes struct {
}

type DownloadChapterReq struct {
	g.Meta   `path:"/book/source/chapter-download" tags:"Admin,BookSource" method:"post" summary:"书籍下载指定的源"`
	BookId   int             `p:"book_id" v:"required"`
	SourceId int             `p:"source_id" v:"required" description:"指定源ID"`
	Chapters []model.Chapter `p:"chapters" description:"指定的章节列表下载"`
}

type DownloadChapterRes struct {
}

type BookSourceChapterDetailReq struct {
	g.Meta   `path:"/book/source/:source_id/chapter/detail/:index" tags:"Admin,BookSource" method:"get" summary:"书籍源章节详情"`
	SourceId int `p:"source_id"`
	Index    int `p:"index" v:"required"`
}

type BookSourceChapterDetailRes struct {
	Content string `json:"content"`
	Title   string `json:"title"`
}
