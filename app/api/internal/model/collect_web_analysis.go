package model

type SaveRequestAnalysisInput struct {
	Date   string
	Domain string
}

type AnalysisRequestResultInput struct {
	Date   string
	Domain string // 域名
	Code   int    // http 状态码
	Failed string // 失败原因
}

type AnalysisCollectWebWithDayInput struct {
	Day int
}

type AnalysisCollectWebWithDayOutput struct {
	Analysis map[int]map[string]CollectWebCount
}

type CollectWebCount struct {
	Count  int
	Failed int
}

type AnalysisCollectWeb struct {
	Date         string `json:"date"`
	CollectWebId int    `json:"collect_web_id"`
	Count        int    `json:"count"`
	FailedCount  int    `json:"failed_count"`
}
