package book

import (
	"context"
	"github.com/gogf/gf/v2/errors/gerror"
	ctx2 "jwz_easy/app/api/internal/const/ctx"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/model/do"

	"jwz_easy/app/api/api/book/v1"
)

func (c *ControllerV1) BookFeedback(ctx context.Context, req *v1.BookFeedbackReq) (res *v1.BookFeedbackRes, err error) {
	_, err = dao.BookFeedback.Ctx(ctx).Insert(do.BookFeedback{
		Uid:     ctx.Value(ctx2.UID),
		Ip:      ctx.Value(ctx2.ClientIp),
		Content: req.Content,
		BookId:  req.BookId,
	})

	return nil, gerror.Cause(err)
}
