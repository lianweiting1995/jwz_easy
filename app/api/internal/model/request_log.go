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

type AnalysisDomainCountOutput struct {
	Analysis []AnalysisDomainCount
}

type AnalysisDomainCount struct {
	Domain       string `json:"host"`
	IPCount      int    `json:"ip_count"`
	RequestCount int    `json:"request_count"`
	Date         string `json:"date"`
}

type DomainCount struct {
	Count  int    `json:"count"`
	Domain string `json:"host"`
	Date   string `json:"date"`
}

type DomainIpCount struct {
	Count  int    `json:"count"`
	Domain string `json:"host"`
	Date   string `json:"date"`
}

type RequestLogAnalysisGroupOutput struct {
	Group []RequestLogAnalysisGroup
}

type RequestLogAnalysisGroup struct {
	IP     string `json:"ip"`
	Domain string `json:"host"`
	Count  int    `json:"count"`
}
