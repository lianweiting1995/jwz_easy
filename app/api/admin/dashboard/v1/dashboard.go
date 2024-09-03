package v1

import "github.com/gogf/gf/v2/frame/g"

type DashboardReq struct {
	g.Meta `path:"/dashboard" method:"get" tags:"Admin,Dashboard" summary:"控制台"`
}

type DashboardRes struct {
	BookReadAnalysis []BookUv `json:"uv_analysis" description:"书籍阅读统计"`
	IpAnalysis       []Ip     `json:"ip_analysis" description:"IP请求统计"`
	DomainAnalysis   []Domain `json:"domain_analysis" description:"域名请求统计"`
}

type BookUv struct {
	BookName string `json:"book_name"`
	Count    int    `json:"count"`
}

type Ip struct {
	Ip    string `json:"ip"`
	Count int    `json:"count"`
}

type Domain struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}
