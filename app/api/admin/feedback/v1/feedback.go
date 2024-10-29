package v1

import "github.com/gogf/gf/v2/frame/g"

type FeedbackListReq struct {
	g.Meta   `path:"/feedback" method:"get" tags:"Admin,Feedback" summary:"反馈列表"`
	Status   int `p:"status" v:"in:1,2,3" description:"状态：1=待处理，2=已处理，3=暂不处理"`
	Page     int `p:"page" v:"required"`
	PageSize int `p:"page_size" v:"required"`
}

type FeedbackListRes struct {
	List  []Feedback `json:"list"`
	Count int        `json:"count"`
}

type Feedback struct {
	ID         uint   `json:"id"`
	IP         string `json:"ip"`
	Content    string `json:"content"`
	HandleBack string `json:"handle_back"`
	Status     int    `json:"status"`
	CreatedAt  string `json:"created_at"`
	UpdatedAt  string `json:"updated_at"`
}

type FeedbackSaveReq struct {
	g.Meta     `path:"/feedback/:id" method:"put" tags:"Admin,Feedback" summary:"反馈更新"`
	ID         uint   `json:"id"`
	HandleBack string `json:"handle_back"`
	Status     int    `json:"status"`
}

type FeedbackSaveRes struct {
}

type FeedbackHandleReq struct {
	g.Meta `path:"/feedback" method:"put" tags:"Admin,Feedback" summary:"反馈处理"`
	Type   int   `p:"type" v:"required|in:1,2" description:"处理类型：1=删除"`
	Ids    []int `p:"ids" v:"required"`
	Status int   `p:"status" v:"required|in:1,2,3" description:"状态"`
}

type FeedbackHandleRes struct {
}
