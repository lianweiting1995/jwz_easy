package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

type DashboardReq struct {
	g.Meta `path:"/dashboard" method:"get" tags:"Admin,Dashboard" summary:"控制台"`
	Day    int `p:"day" description:"展示的天数"`
}

type DashboardRes struct {
	BookReadAnalysis []Data `json:"uv_analysis" description:"书籍阅读统计"`
	IpAnalysis       []Data `json:"ip_analysis" description:"IP请求统计"`
	DomainAnalysis   []Data `json:"domain_analysis" description:"域名请求统计"`
}

type Data struct {
	Date  string `json:"date"`
	Type  string `json:"type"`
	Value int    `json:"value"`
}

type VisitReq struct {
	g.Meta `path:"/dashboard/visit" method:"get" tags:"Admin,Dashboard" summary:"访问量"`
}

type VisitRes []Visit

type Visit struct {
	Domain  string `json:"domain"`
	Count   int    `json:"count"`
	IpCount int    `json:"ip_count"`
}

type UpdateBookReq struct {
	g.Meta `path:"/dashboard/update-book" method:"get" tags:"Admin,Dashboard" summary:"更新的书籍数"`
}

type UpdateBookRes []Data

type CollectWebAnalysisReq struct {
	g.Meta `path:"/dashboard/collect-web" method:"get" tags:"Admin,Dashboard" summary:"站点采集统计"`
}

type CollectWebAnalysisRes []CollectWeb

type CollectWeb struct {
	Total      int    `json:"total" description:"总计"`
	Failed     int    `json:"failed" description:"异常"`
	Date       string `json:"date" description:"日期"`
	CollectWeb string `json:"collect_web" description:"站点名称"`
}

type ReadListReq struct {
	g.Meta `path:"/dashboard/read-list" method:"get" tags:"Admin,Dashboard" summary:"阅读榜单"`
}

type ReadListRes []Book

type Book struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Cover string `json:"cover"`
	Desc  string `json:"desc"`
}

type ReadUvReq struct {
	g.Meta `path:"/dashboard/read-uv" method:"get" tags:"Admin,Dashboard" summary:"阅读统计"`
}

type ReadUvRes []Data

type IPVisitorReq struct {
	g.Meta `path:"/dashboard/ip-visitor" method:"get" tags:"Admin,Dashboard" summary:"IP访问记录"`
}

type IPVisitorRes map[string][]IP

type IP struct {
	IP    string `json:"ip"`
	Count int    `json:"count"`
}

type SearchReq struct {
	g.Meta `path:"/dashboard/search-list" method:"get" tags:"Admin,Dashboard" summary:"检索关键字"`
}

type SearchRes []string

type FeedbackReq struct {
	g.Meta `path:"/dashboard/feedback" method:"get" tags:"Admin,Dashboard" summary:"待处理反馈列表"`
}

type FeedbackRes []Feedback

type Feedback struct {
	ID   int    `json:"id"`
	Desc string `json:"title"`
	Date string `json:"date"`
}
