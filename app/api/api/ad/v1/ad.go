package v1

import "github.com/gogf/gf/v2/frame/g"

type AdReq struct {
	g.Meta `path:"/ad" method:"get" tags:"Ad" summary:"get advertise list"`
	Type   int
	Limit  int
}

type AdRes struct {
	g.Meta `mime:"application/json"`
	Ads    []Ad `p:"ads"`
}

type Ad struct {
	Image string `p:"image"`
	Url   string `p:"url"`
	Title string `p:"title"`
	Desc  string `p:"desc"`
}
