package v1

import "github.com/gogf/gf/v2/frame/g"

type AdReq struct {
	g.Meta `path:"/api/v1/ad" method:"get" tags:"Ad" summary:"get advertise list"`
}

type AdRes struct {
	g.Meta `mime:"application/json"`
}
