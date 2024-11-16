package v1

import "github.com/gogf/gf/v2/frame/g"

type DemoReq struct {
	g.Meta `path:"/demo/1" method:"get" tags:"demo" summary:"demo test 1"`
}

type DemoRes struct {
	g.Meta `mine:"application/json"`
}
