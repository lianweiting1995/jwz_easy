package v1

import "github.com/gogf/gf/v2/frame/g"

type BookFeedbackReq struct {
	g.Meta  `path:"/book/feedback/:book_id" tags:"Feedback" method:"post" summary:"submit book exception"`
	BookId  uint   `p:"book_id"`
	Content string `p:"content"`
}

type BookFeedbackRes struct {
	g.Meta `mime:"application/json"`
}
