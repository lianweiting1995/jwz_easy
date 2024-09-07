package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

type DashboardReq struct {
	g.Meta `path:"/dashboard" method:"get" tags:"Admin,Dashboard" summary:"控制台"`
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
