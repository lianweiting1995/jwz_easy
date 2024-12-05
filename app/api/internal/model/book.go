package model

import (
	"jwz_easy/app/api/internal/const/sex"
	"time"

	"github.com/gogf/gf/v2/os/gtime"

	"jwz_easy/app/api/internal/model/entity"
)

type BookInput struct {
	AuthorId      uint
	Title         string
	Description   string
	Cover         string
	CollectBookId int
}

type BookListInput struct {
	CategoryId   int
	Keyword      string
	FilterType   int // 检索方式：0=gofund的检索;1=数据库like检索
	TagId        int
	PageSize     int
	Page         int
	Type         string
	AuthorId     int
	Ids          []int
	LastUpdateAt string
	AddAt        string
	Sex          int // 检索的性别类型
}

type BookListOutput struct {
	Count int
	Books []Book
}

type Book struct {
	Id               uint
	Author           string
	AuthorId         uint
	Title            string
	Cover            string
	Description      string
	LastUpdate       *gtime.Time
	Tags             []BookTag
	Cates            []BookCate
	IsFinish         bool
	Status           int
	LastBookSourceId uint64
	AddAt            *gtime.Time
	LastChapter      string
	CreatedAt        *gtime.Time
}

type BookCate struct {
	ID   uint
	Name string
}

type BookTag struct {
	Id   uint
	Name string
}

type BookDelInput struct {
	Id int
}

type BookDetailInput struct {
	ID int
}

type BookChapterSourceIntput struct {
	BookSourceId int
}

type BookChapterSourceOutput struct {
	CustomRule    string
	Rule          string
	Url           string
	DescUrl       string
	Domain        string
	BookId        uint
	Content       []byte
	IsProxy       bool
	IsFinish      bool
	CollectWebId  uint
	LastUpdate    *gtime.Time // 最后的更新时间
	LastCollect   time.Time   // 内容的最后采集时间
	Chapters      []Chapter   // 章节列表
	LastPageIndex int         // 最后采集的章节分页
	Cover         string
	Title         string
	Desc          string
	Author        string
	Book          entity.Book
	CollectType   CollectType // 采集类型
}

type BookListTabInput struct {
	Type  string // 类型：recommend=推荐，new=新人，finish=完结
	Limit int
}

type BookListTabOutput struct {
	Items []Book
}

type RankInput struct {
	Type     string
	Sex      sex.Sex
	LastId   int
	Page     int
	PageSize int
}

type RankOutput struct {
	Count int
	Books []Book
}

type CacheRankInput struct {
	CacheKey string
	BookLogs []entity.BookLog
	Books    []entity.Book
	Sex      sex.Sex
}

type CacheRankOutput struct {
	Count int
	Books []Book
}

type BookUpdateInput struct {
	Id           int64
	BookSourceId int64
}

type BookUpdateOutput struct {
}

type BookSaveInput struct {
	CollectWebId  int
	CollectUrl    string // 采集章节链接
	DescUrl       string // 采集详情链接
	Name          string
	Cover         string
	Author        string
	LastUpdated   time.Time
	Category      []string
	Description   string
	Tags          []string
	Body          []byte
	Chapters      []Chapter
	LastPageIndex int                    // 最后章节分页的位置
	FontSize      int                    // 全本字数
	Status        *CollectBookStatusType // 状态
}

// BookChapter 章节结构体
type BookChapter struct {
	Index int    `json:"index"` // 所在位置索引
	Title string `json:"title"` // 标题
	Path  string `json:"path"`  // 保存的相对位置
}

type CreateBookChapterContentInput struct {
	Data        []byte
	Id          int
	Title       string
	ChapterName string
	Index       int
}

type SaveBookToDiskOutput struct {
	RelatePath string
}

type DownloadBookPath struct {
	Id          int
	Title       string
	ChapterName string
	Index       int
}

type SaveBookChapterInput struct {
	BookId      int
	ChapterName string
	Index       int
	Path        string
}

type SaveBookInput struct {
	ID               uint // 书籍ID
	Category         entity.Category
	Author           string
	BookName         string
	Sources          []BookSource // 采集的源
	Domains          []string     // 采集源的域名
	BookIntro        string       // 简介
	CollectSourceUrl string       // 采集的源数据接口
	Tags             []string     // 标签数据
	BookFinish       int          // 是否完结：1=已完结
	DomainRules      map[string]struct {
		Name string
		Rule map[string]interface{}
	} // 域名采集规则
	BookSourceId uint // 采集的目标源ID
	Cover        string
	AddTime      int64  // 添加时间
	UpTime       string // 更新时间
	BookAllVisit int    // 浏览量
	IsShow       *int   // 是否展示
	IsRecommend  *int   // 是否推荐
}

type BookSource struct {
	Url           string // 采集链接
	ChapterNumber int    // 章节数
	LastChapter   string // 最后的章节
}

type SaveBookOutput struct {
}

type GetBookChapterContentInput struct {
	BookId uint
	Index  int
}

type GetPathContentInput struct {
	Path string
}

type SaveBookChapterContentInput struct {
	BookId      uint
	Index       int
	ChapterName string
	Data        []byte
}

type SaveBookChapterContentOutput struct {
	RelatePath string
}

type DelBookChapterContentInput struct {
	BookId uint
	Index  []int
}

type CleanBookChapterContentInput struct {
	BookId               uint
	NextDownloadSourceId int // 下次下载的资源ID
}

type ChapterListWithBookInput struct {
	BookId uint
	Book   *entity.Book
}

type DownloadCoverInput struct {
	BookId uint
	Cover  string
}
