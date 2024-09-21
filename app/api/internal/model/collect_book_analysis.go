package model

type SaveCollectBookAnalysisInput struct {
	Date         string
	Domain       string
	CollectWebId int
}

type CollectBookAnalysisInput struct {
	Date string
	Url  string
}

type UpdateBookAnalysisWithDateInput struct {
	Date string
}

type UpdateBookAnalysisWithDateOutput struct {
	Analysis []UpdateBookAnalysis
}

type UpdateBookAnalysis struct {
	Date  string `json:"date"`
	Count int    `json:"count"`
}

type UpdateBookAnalysisWithDayInput struct {
	Day int
}

type UpdateBookAnalysisWithDayOutput struct {
	Analysis []UpdateBookAnalysis
}
