package v1

import "github.com/gogf/gf/v2/frame/g"

type JobsReq struct {
	g.Meta `path:"/job" tags:"Admin,Job" method:"get" summary:"获取任务列表"`
}

type JobsRes struct {
	g.Meta `mime:"application/json"`
}

type JobDetailReq struct {
	g.Meta `path:"/job/:id" tags:"Admin,Job" method:"get" summary:"任务详情"`
	ID     int `p:"id"`
}

type JobDetailRes struct {
	g.Meta `mime:"application/json"`
}

type JobPushReq struct {
	g.Meta `path:"/job/push" tags:"Admin,Job" method:"post" summary:"任务投递"`
}

type JobPushRes struct {
	g.Meta `mime:"application/json"`
}
