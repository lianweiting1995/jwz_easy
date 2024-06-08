package v1

import "github.com/gogf/gf/v2/frame/g"

type AdReq struct {
	g.Meta `path:"/cds" method:"get" tags:"Ad" summary:"get advertise list"`
	Type   int
	Limit  int
}

type AdRes struct {
	g.Meta `mime:"application/json"`
	Ads    []Ad `json:"ads"`
}

type Ad struct {
	Image  string `json:"image"`
	Url    string `json:"url"`
	Title  string `json:"title"`
	Desc   string `json:"desc"`
	Target int    `json:"target"`
}
