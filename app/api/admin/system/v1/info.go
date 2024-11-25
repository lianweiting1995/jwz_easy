package v1

import "github.com/gogf/gf/v2/frame/g"

type InfoReq struct {
	g.Meta `path:"/system/info" method:"get" tags:"Admin,system,info" summary:"用户信息"`
}

type InfoRes struct {
	Disk   Status    `json:"disk"`
	Memory Status    `json:"memory"`
	CPU    CpuStatus `json:"cpu"`
}

type CpuStatus struct {
	Status
	Cores int `json:"cores"`
}

type Status struct {
	Usage   float64 `json:"usage"`
	Total   float64 `json:"total"`
	Free    float64 `json:"free"`
	Percent float64 `json:"percent"`
}
