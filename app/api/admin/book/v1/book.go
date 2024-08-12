package v1

import "github.com/gogf/gf/v2/frame/g"

type BookListReq struct {
	g.Meta   `path:"/book" tags:"Admin,Book" method:"get" summary:"书籍列表"`
	Keyword  string `p:"keyword"`
	Page     int    `p:"pageNum" v:"required"`
	PageSize int    `p:"pageSize" v:"required|max:100"`
	Match    int    `p:"match" description:"匹配模式：0=前缀匹配,1=全局匹配"`
}

type BookListRes struct {
	g.Meta `mime:"application/json"`
	List   []Book `json:"list"`
	Total  int    `json:"total"`
}

type Book struct {
	ID           uint       `json:"id"`
	Title        string     `json:"title"`
	Desc         string     `json:"desc"`
	Author       string     `json:"author"`
	AuthorId     uint       `json:"author_id"`
	Cover        string     `json:"cover"`
	IsFinish     int        `json:"is_finish"`
	LastUpdateAt string     `json:"last_update_at"`
	CreateAt     string     `json:"create_at"`
	UpdateAt     string     `json:"update_at"`
	Sources      []Source   `json:"sources"`    // 源
	Categories   []Category `json:"categories"` // 分类
	Tags         []Tag      `json:"tags"`       // 标签
}

type Category struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}

type Tag struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}

type Source struct {
	SourceId   uint   `json:"id"`
	WebName    string `json:"web_name"`
	RequestUrl string `json:"request_url"`
	WebId      int    `json:"web_id"`
}

type BookCreateReq struct {
	g.Meta      `path:"/book" tags:"Admin,Book" method:"put" summary:"创建书籍"`
	Title       string   `p:"title" v:"required" description:"标题"`
	Description string   `p:"description" description:"简介"`
	Cover       string   `p:"cover" description:"封面"`
	Author      string   `p:"author" v:"required" description:"作者"`
	IsFinish    int      `p:"is_finish" v:"required|in:1,2" description:"书籍状态：1=已完结,2=连载中"`
	Sources     []string `p:"sources" v:"required" description:"书籍源"`
	Tags        []string `p:"tags" description:"书籍标签"`
	CategoryId  int      `p:"categoryId" description:"书籍分类"`
}

type BookCreateRes struct {
	g.Meta `mime:"application/json"`
	ID     int `json:"id"`
}

type BookSaveReq struct {
	g.Meta      `path:"/book/:id" tags:"Admin,Book" method:"post" summary:"更新书籍数据"`
	ID          uint   `p:"id" v:"required"`
	Title       string `p:"title" v:"required" description:"标题"`
	Description string `p:"description" v:"required" description:"简介"`
	Cover       string `p:"cover" description:"封面"`
	Author      string `p:"author" description:"作者"`
	IsFinish    int    `p:"is_finish" v:"in:1,2" description:"书籍状态：1=已完结,2=连载中"`
}

type BookSaveRes struct {
	g.Meta `mime:"application/json"`
}

type BookDelReq struct {
	g.Meta `path:"/book/:id" tags:"Admin,Book" method:"delete" summary:"删除书籍"`
	ID     int `json:"id"`
}

type BookDelRes struct {
	g.Meta `mime:"application/json"`
}

type UpdateBookDetailReq struct {
	g.Meta `path:"/book/:id/update-book-detail" tags:"Admin,Book" method:"get" summary:"从网络源更新书籍信息"`
	ID     uint `p:"id"`
}

type UpdateBookDetailRes struct {
	g.Meta `mime:"application/json"`
}
