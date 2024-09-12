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
