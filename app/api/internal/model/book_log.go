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

type AnalysisBookLogOutput struct {
	List map[string]map[string]int
}

type BookLogAnalysis struct {
	Count  int    `json:"count"`
	BookId int    `json:"book_id"`
	Date   string `json:"date"`
}
