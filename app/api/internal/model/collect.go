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
	Data []byte
}

type SaveBookSourceInput struct {
	Data         []byte
	BookId       uint
	BookSourceId uint
	AnalysisUrl  string
	Source       int
}
