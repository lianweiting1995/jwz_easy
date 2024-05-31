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
	Url          string
	Rules        string
	CustomRules  string
	IsProxy      bool
	Index        uint   // 当前的章节位置
	ChapterName  string // 章节名称
	BookSourceId uint   // 书籍源ID
	BookName     string // 书籍名称
}
type CollectContentOutput struct {
	Content []byte
}

type CollectChapterInput struct {
	Url         string
	Rules       string
	CustomRules string
	Data        []byte
	IsProxy     bool
}

type CollectChapterOutput struct {
	Chapters []Chapter
	Content  []byte
}

type Chapter struct {
	Url  string
	Name string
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
	Tags        []string
}
