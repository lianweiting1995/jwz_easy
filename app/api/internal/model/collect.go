package model

import (
	"time"
)

type SaveBooksInput struct {
	Data             []byte
	CategoryId       int
	CategorySourceId int
	Page             int
}

type SaveBooksOutput struct {
	CreateBooksNumber int
}

type GetBooksInput struct {
	CategoryId int
	Page       int
}

type GetBooksOutput struct {
	Data     []byte
	HttpCode int
}

type GetBookSourceInput struct {
	BookSourceId uint
}

type GetBookSourceOutput struct {
	Status int
	Data   []byte
}

type SaveBookSourceInput struct {
	Data         []byte
	BookSourceId uint
}

type CollectContentInput struct {
	Url          string
	Rules        string
	CustomRules  string
	Content      []byte // 已有的数据内容
	IsProxy      bool
	Index        uint   // 当前的章节位置
	ChapterName  string // 章节名称
	BookSourceId uint   // 书籍源ID
	BookName     string // 书籍名称
	ForceRefresh bool   // 是否强制刷新
	Proxy        string // 代理地址
}
type CollectContentOutput struct {
	Content []byte
}

type CollectContentWithSourceInput struct {
	SourceId       int
	Index          int
	IsForceRefresh bool
}

type CollectContentWithSourceOutput struct {
	Content     []byte
	LastChapter *Chapter
	NextChapter *Chapter
	Count       int
	Name        string
	BookId      uint
}

type AnalysisBookInput struct {
	Url           string      // 请求连接（简介+章节）
	DescUrl       string      // 简介详情
	ChapterUrl    string      // 章节详情
	CollectType   CollectType // 采集方式
	Rules         any
	CustomRules   any
	IsProxy       bool
	LastPageIndex int    // 最后检索的章节的位置
	Body          []byte // 内容
	Proxy         string // 代理地址
}

type AnalysisBookOutput struct {
	LastRequestUri string `json:"last_request_uri"` // 最后请求的链接
	Chapters       []Chapter
	LastPageIndex  int // 最后检索的章节的位置
	Content        []byte
	LastUpdate     time.Time
	Cover          string
	Title          string
	Category       []Category
	Author         string
	Desc           string
	Status         CollectBookStatusType // 书籍的状态
	FontSize       int                   // 全书字数
}

type Chapter struct {
	Url   string             `json:"url"`
	Name  string             `json:"name"`
	Index uint               `json:"index"` // 所在的位置
	Type  CollectChapterType `json:"type"`  // 类型：0=章节，1=章节标题
}

type PushGofundInput struct {
	BookId   uint32
	BookName string
	Author   struct {
		Id   uint
		Name string
	}
	Description string
	Cover       string
	Tags        []BookTag
	Cates       []BookCate
}

type BookDataInput struct {
	BookId       uint32
	CollectWebId uint64
	BookSourceId int
}

type BookDataOutput struct {
	Cover         string
	UpdateAt      time.Time
	SourceId      int
	Body          []byte
	LastChapter   string
	Status        int
	ChapterNumber int        // 章节数
	Chapters      []Chapter  // 章节列表
	CollectWeb    CollectWeb // 采集的站点
}

type CollectWeb struct {
	CustomRule string // 采集自定义的规则
	Rule       string // 采集的规则
	Id         uint   // 采集的站点ID
	Name       string
	Domain     string
}
