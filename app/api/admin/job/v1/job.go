package v1

import "github.com/gogf/gf/v2/frame/g"

type JobsReq struct {
	g.Meta   `path:"/job" tags:"Admin,Job" method:"get" summary:"获取任务列表"`
	Type     uint `json:"type"`
	Page     int  `json:"pageNum"`
	PageSize int  `json:"pageSize"`
}

type JobsRes struct {
	g.Meta `mime:"application/json"`
	List   []Job `json:"list"`
	Total  int   `json:"total"`
}

type Job struct {
	ID        uint   `json:"id"`
	Name      string `json:"name"`
	Desc      string `json:"desc"`
	Type      uint   `json:"type"`
	Params    string `json:"params"`
	State     uint   `json:"state"`
	RunTime   string `json:"run_time"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type JobRunTimeReq struct {
	g.Meta `path:"/job/runtime" tags:"Admin,Job" method:"get" summary:"运行方式"`
}

type JobRunTimeRes struct {
	Items []RunTime `json:"items"`
}

type RunTime struct {
	Name  string `json:"name"`
	Desc  string `json:"desc"`
	Value string `json:"value"`
}

type JobTypesReq struct {
	g.Meta `path:"/job/types" tags:"Admin,Job" method:"get" summary:"任务类型"`
}

type JobTypesRes struct {
	g.Meta `mime:"application/json"`
	Items  []JobType `json:"items"`
}

type JobType struct {
	Name   string `json:"name" description:"任务类型明"`
	Type   int    `json:"type" description:"任务类型标识"`
	Params any    `json:"params" description:"参数"`
}

type JobDetailReq struct {
	g.Meta `path:"/job/:id" tags:"Admin,Job" method:"get" summary:"任务详情"`
	ID     uint `p:"id"`
}

type JobDetailRes struct {
	g.Meta  `mime:"application/json"`
	ID      uint   `json:"id"`
	Name    string `json:"name"`
	Desc    string `json:"desc"`
	Params  string `json:"params"`
	State   uint   `json:"state"`
	RunTime string `json:"runtime"`
}

type JobCreateReq struct {
	g.Meta  `path:"/job" tags:"Admin,Job" method:"post" summary:"任务创建"`
	Name    string `p:"name" v:"required"`
	Desc    string `p:"desc"`
	Params  string `p:"params" v:"required"`
	State   int    `p:"state" v:"required|in:0,1"`
	RunTime string `p:"runtime" v:"required"`
	Type    int    `p:"type" v:"required|in:1,2,3,4,5,6,7,8,9,10,999"`
}

type JobCreateRes struct {
	g.Meta `mime:"application/json"`
}

type JobSaveReq struct {
	g.Meta  `path:"/job/:id" tags:"Admin,Job" method:"put" summary:"任务更新"`
	ID      uint   `p:"id"`
	Type    int    `p:"type" v:"required|in:1,2,3,4,5,6,7,8,9,10,999"`
	Desc    string `p:"desc"`
	Params  string `p:"params" v:"required"`
	State   int    `p:"state" v:"required|in:0,1"`
	RunTime string `p:"runtime" v:"required"`
}

type JobSaveRes struct {
	g.Meta `mime:"application/json"`
}

type JobPushReq struct {
	g.Meta `path:"/job/push" tags:"Admin,Job" method:"post" summary:"临时任务投递"`
	Type   int    `p:"type" v:"required|in:1,2,3,4,5,6,7,8,9,10,999" description:"任务类型标识"`
	Params string `p:"params" v:"required" description:"参数"`
	Name   string `p:"name" v:"required" description:"任务名称"`
}

type JobPushRes struct {
	g.Meta `mime:"application/json"`
}

type JobDelReq struct {
	g.Meta `path:"/job/:id" tags:"Admin,Job" method:"delete" summary:"删除任务"`
	ID     uint `json:"id"`
}

type JobDelRes struct {
	g.Meta `mime:"application/json"`
}

type CollectWebsReq struct {
	g.Meta `path:"/job/collect_web" tags:"Admin,Job" method:"get" summary:"获取站点"`
}

type CollectWebsRes []CollectWeb

type CollectWeb struct {
	Name string `json:"name"`
	ID   int    `json:"id"`
}

type BooksReq struct {
	g.Meta  `path:"/job/book" tags:"Admin,Job" method:"get" summary:"获取书籍列表"`
	Keyword string `p:"keyword"`
	Ids     []uint `p:"ids"`
}

type BooksRes []Book

type Book struct {
	ID    uint   `json:"id"`
	Title string `json:"name"`
	Cover string `json:"cover"`
}
