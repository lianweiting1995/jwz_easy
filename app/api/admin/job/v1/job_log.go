package v1

import "github.com/gogf/gf/v2/frame/g"

type JobLogReq struct {
	g.Meta   `path:"/job-log" method:"get" tags:"Admin,Job" summary:"任务执行日志列表"`
	Name     string `p:"name"` // 检索任务类型
	Page     int    `p:"pageNum" v:"required"`
	PageSize int    `p:"pageSize" v:"required|max:100"`
}

type JobLogRes struct {
	g.Meta `mime:"application/json"`
	List   []JobLog `json:"list"`
	Count  int      `json:"count"`
}

type JobLog struct {
	ID     uint   `json:"id"`
	Name   string `json:"name"`
	Params string `json:"params"`
	Status int    `json:"status"`
	Failed string `json:"failed"`
	ExecAt string `json:"exec_at"`
}
