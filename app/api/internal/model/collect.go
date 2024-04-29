package model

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
	AnalysisUrl  string
	Source       int
}

type CollectContentInput struct {
	Url       string
	Rules     string
	Data      []byte
	PrefixUrl string
}
type CollectContentOutput struct {
	Content []byte
}

type CollectChapterInput struct {
	Url       string
	Rules     string
	Data      []byte
	PrefixUrl string
	IsProxy   bool
	IsUseFlar bool // 是否使用绕开五秒盾的方式，请求失败，请用 `make flar` 去启动一个容器
}

type CollectChapterOutput struct {
	Chapters []Chapter
}

type Chapter struct {
	Url  string
	Name string
}
