package v1

import "github.com/gogf/gf/v2/frame/g"

type BookListReq struct {
	g.Meta            `path:"/book" tags:"Admin,Book" method:"get" summary:"书籍列表"`
	Keyword           string `p:"keyword" description:"检索内容"`
	KeywordType       string `p:"keyword_type" v:"in:title,author,id" description:"检索类型"`
	Page              int    `p:"page" v:"required"`
	PageSize          int    `p:"page_size" v:"required|max:1000"`
	Match             int    `p:"match" description:"匹配模式：0=前缀匹配,1=全局匹配"`
	CollectWebId      int    `p:"collect_web_id" description:"站点ID"`
	CategoryId        int    `p:"category_id" description:"分类ID"`
	TagId             int    `p:"tag_id" description:"标签ID"`
	SortField         string `p:"sort_field" v:"in:id,updated_at,created_at"`
	SortOrder         string `p:"sort_order" v:"in:descend,ascend"`
	AuthorId          int    `p:"author_id" description:"作者ID"`
	ID                int    `p:"id" description:"指定的数据ID"`
	IsRecommend       *int   `p:"is_recommend" description:"nil=全部,0=未推荐,1=推荐"`
	WaitUpdate        bool   `p:"wait_update" description:"等待更新"`
	StartLastUpdateAt string `p:"start_last_update_at" description:"更新日期的起始检索位置"`
	EndLastUpdateAt   string `p:"end_last_update_at" description:"更新日期的终止检索位置"`
	IsShow            *int   `p:"is_show" description:"nil=全部,0=下架,1=上架"`
	IsFinish          bool   `p:"is_finish" description:"是否完结"`
}

type BookListRes struct {
	g.Meta `mime:"application/json"`
	List   []Book `json:"list"`
	Total  int    `json:"total"`
}

type Book struct {
	ID                 uint     `json:"id" description:"ID"`
	Title              string   `json:"title" description:"标题"`
	Desc               string   `json:"desc" description:"简介"`
	Author             string   `json:"author" description:"作者"`
	AuthorId           uint     `json:"author_id"`
	Cover              string   `json:"cover"`
	IsFinish           int      `json:"is_finish" description:"是否完结"`
	IsShow             int      `json:"is_show" description:"是否展示"`
	IsRecommend        int      `json:"is_recommend" description:"是否推荐"`
	LastUpdateAt       string   `json:"last_update_at"`
	CreateAt           string   `json:"created_at"`
	UpdateAt           string   `json:"updated_at"`
	Sources            []Source `json:"sources"`              // 源
	Category           Category `json:"category"`             // 分类
	Tags               []Tag    `json:"tags"`                 // 标签
	DownloadChapterLen int      `json:"download_chapter_len"` // 章节长度
	DownloadSourceId   int      `json:"download_source_id"`   // 下载的源ID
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
	WebId      uint   `json:"web_id"`
	Status     bool   `json:"status"`
	Cache      bool   `json:"cache" description:"是否存在缓存"`
}

type BookDetailReq struct {
	g.Meta `path:"/book/:id" tags:"Admin,Book" method:"get" summary:"书籍详情"`
	ID     uint `p:"id"`
}

type BookDetailRes Book

type BookCreateReq struct {
	g.Meta   `path:"/book" tags:"Admin,Book" method:"post" summary:"创建书籍"`
	BookMeta // 书籍源信息
}

type BookCreateRes struct {
	g.Meta `mime:"application/json"`
	ID     int `json:"id"`
}

type BookMeta struct {
	Title       string       `p:"title" v:"required" description:"标题"`
	Description string       `p:"description" description:"简介"`
	Cover       string       `p:"cover" description:"封面"`
	Author      string       `p:"author" v:"required" description:"作者"`
	IsFinish    int          `p:"is_finish" v:"required|in:1,2,3" description:"书籍状态：1=已完结,2=连载中,3=已断更"`
	Tags        []string     `p:"tags" description:"书籍标签"`
	CategoryId  int          `p:"category_id" v:"required" description:"书籍分类"`
	Source      []BookSource `p:"source" v:"required" description:"书籍来源"`
	IsShow      int          `p:"is_show" v:"in:0,1" description:"是否上架"`
	IsRecommend int          `p:"is_recommend" v:"in:0,1" description:"是否上架"`
}

type BookSaveReq struct {
	g.Meta   `path:"/book/:id" tags:"Admin,Book" method:"put" summary:"更新书籍数据"`
	BookMeta      // 书籍源信息
	ID       uint `p:"id" v:"required"`
}

type BookSource struct {
	Id           int    `p:"id" description:"源ID"`
	Url          string `p:"url" v:"required" description:"采集的源站链接"`
	CollectWebId int    `p:"collect_web_id" v:"required" description:"采集的源站地址"`
}

type BookSaveRes struct {
	g.Meta `mime:"application/json"`
}

type BookDelReq struct {
	g.Meta `path:"/book" tags:"Admin,Book" method:"delete" summary:"删除书籍"`
	Ids    []int `json:"ids" p:"required"`
}

type BookDelRes struct {
	g.Meta `mime:"application/json"`
}

type CollectWebsReq struct {
	g.Meta `path:"/book/collect-web" method:"get" tags:"Admin,Book,CollectWeb" summary:"站点列表"`
}

type CollectWebsRes []CollectWeb

type CollectWeb struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}

type TagsReq struct {
	g.Meta `path:"/book/tags" method:"get" tags:"Admin,Book,Tag" summary:"标签列表"`
}

type TagsRes []Tag

type CategoriesReq struct {
	g.Meta `path:"/book/categories" method:"get" tags:"Admin,Book,Category" summary:"分类列表"`
}

type CategoriesRes []Category

type RecentlyReadReq struct {
	g.Meta    `path:"/book/recently-read" method:"get" tags:"Admin,Book,Recently" summary:"最近阅读"`
	StartDate string `p:"start_date" v:"required" description:"开始时间"`
	EndDate   string `p:"end_date" v:"required" description:"结束时间"`
}

type RecentlyReadRes struct {
	Total int            `json:"total"`
	List  []RecentlyRead `json:"list"`
}

type RecentlyRead struct {
	BookId       uint   `json:"book_id"`
	Title        string `json:"title"`
	Cover        string `json:"cover"`
	Author       string `json:"author"`
	LastUpdateAt string `json:"last_update_at" description:"最后更新时间"`
	PV           uint   `json:"pv" description:"点击数"`
	Trend        int    `json:"trend" description:"趋势"`
}

type BookPvReq struct {
	g.Meta    `path:"/book/recently-read/pv/:book_id" method:"get" tags:"Admin,Book" summary:"指定书籍最近的点击数"`
	BookId    uint   `p:"book_id" description:"书籍ID"`
	StartDate string `p:"start_date" v:"required" description:"开始时间"`
	EndDate   string `p:"end_date" v:"required" description:"结束时间"`
}

type BookPvRes []Pv

type Pv struct {
	Pv   uint   `json:"pv"`
	Hour string `json:"hour"`
	Date string `json:"date"`
}

type DownloadCoverReq struct {
	g.Meta `path:"/book/cover/download" method:"post" tags:"Admin,Book" summary:"封面下载"`
	BookId []int `p:"book_id" v:"required" description:"书籍ID"`
}

type DownloadCoverRes struct {
}

type RefreshBookReq struct {
	g.Meta `path:"/book/refresh" method:"post" tags:"Admin,Book" summary:"刷新书籍"`
	BookId []uint `p:"book_id" v:"required" description:"书籍ID"`
}

type RefreshBookRes struct {
}

type BookFieldUpdateReq struct {
	g.Meta `path:"/book/field_update" method:"post" tags:"Admin,Book" summary:"书籍指定字段更新"`
	BookId []uint `p:"book_id" v:"required" description:"书籍ID"`
	Value  int    `p:"value" v:"required" description:"值"`
	Field  string `p:"field" v:"required|in:is_show,is_recommend,is_finish" description:"字段名"`
}

type BookFieldUpdateRes struct {
}
