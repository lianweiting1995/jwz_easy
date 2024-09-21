package model

type BookLogInput struct {
	BookId uint
	Date   string
	hour   string
	Source int
}

type AnalysisBookLogInput struct {
	Day int
}

type BookName string
type Date string
type AnalysisBookLogOutput struct {
	List map[BookName]map[Date]int
}

type BookLogAnalysis struct {
	Count  int    `json:"count"`
	BookId int    `json:"book_id"`
	Date   string `json:"date"`
}

type ReadRankListWithPvInput struct {
	Day   int
	Limit int
}

type ReadRankListOutput struct {
	List []*ReadLogRank
}

type ReadLogRank struct {
	PvSum  int `json:"pv_sum"`
	BookId int `json:"book_id"`
}
