package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

type JobUpdateReq struct {
	g.Meta `path:"/job/:job_id" method:"put" tags:"job" summary:"update job data"`
	JobId  int    `p:"job_id"`
	Params string `p:"params"`
}

type JobUpdateRes struct {
	g.Meta `mime:"application/json"`
}
