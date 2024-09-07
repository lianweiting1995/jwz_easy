package model

type RequestLogSaveInput struct {
	IP   string
	Host string
	Uid  int
}

type RequestLogSaveOutput struct {
}

type AnalysisLastDayInput struct {
	Day int
}

type TDomain string
type TDate string
type AnalysisLastDayWithDomainOutput struct {
	RequestAnalysis map[TDomain]map[TDate]int
}

type TIp string
type AnalysisLastDayWithIpOutput struct {
	RequestAnalysis map[TIp]map[TDate]int
}

type AnalysisLog[T TDomain | TIp] struct {
	Flag  T      `json:"flag"` // 标识
	Date  string `json:"date"`
	Count int    `json:"count"`
}
