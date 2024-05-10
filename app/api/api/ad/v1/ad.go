package v1

import "github.com/gogf/gf/v2/frame/g"

type AdReq struct {
	g.Meta `path:"/ad" method:"get" tags:"Ad" summary:"get advertise list"`
	Type   int
}

type AdRes struct {
	g.Meta `mime:"application/json"`
	Ads    []Ad
}

type Ad struct {
	Image string
	Url   string
	Title string
	Desc  string
}
