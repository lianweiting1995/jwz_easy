package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

type JobsReq struct {
	g.Meta   `path:"/job" method:"get" tags:"job" summary:"job list"`
	Page     int    `p:"page" v:"required"`
	PageSize int    `p:"page_size"`
	Keyword  string `p:"keyword"`
}

type JobsRes struct {
	g.Meta `mime:"application/json"`
	Total  int   `json:"total"`
	Items  []Job `json:"items"`
}

type Job struct {
	ID           uint   `json:"id"`
	Name         string `json:"name"`
	Desc         string `json:"desc"`
	State        int    `json:"state"`
	RunTime      string `json:"run_time"`
	Params       string `json:"params"`
	CreatedAt    string `json:"created_at"`
	LastExecTime string `json:"last_exec_time"`
}

type JobUpdateReq struct {
	g.Meta `path:"/job/:job_id" method:"put" tags:"job" summary:"update job data"`
	JobId  int    `p:"job_id"`
	Params string `p:"params"`
}

type JobUpdateRes struct {
	g.Meta `mime:"application/json"`
}
