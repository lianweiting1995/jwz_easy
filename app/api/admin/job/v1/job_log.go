package v1

import "github.com/gogf/gf/v2/frame/g"

type JobLogReq struct {
	g.Meta   `path:"/job-log" method:"get" tags:"Admin,Job" summary:"任务执行日志列表"`
	Name     string `p:"name"` // 检索任务类型
	Page     int    `p:"page" v:"required"`
	PageSize int    `p:"page_size" v:"required|max:100"`
}

type JobLogRes struct {
	g.Meta `mime:"application/json"`
	Name   string `json:"name"`
	Params string `json:"params"`
	Status int    `json:"status"`
	Failed string `json:"failed"`
	ExecAt string `json:"exec_at"`
}

type JobLogDeleteReq struct {
	g.Meta `path:"/job-log/:ids" method:"delete" tags:"Admin,Job" summary:"删除日志"`
	Ids    []int `json:"ids"`
}

type JobLogDeleteRes struct {
	g.Meta `mime:"application/json"`
}
