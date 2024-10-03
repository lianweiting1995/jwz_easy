package book

import (
	"context"
	"github.com/gogf/gf/v2/errors/gerror"
	"jwz_easy/app/api/admin/book/v1"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"
)

func (c *ControllerV1) BookSourceDetail(ctx context.Context, req *v1.BookSourceDetailReq) (res *v1.BookSourceDetailRes, err error) {
	output, err := service.BookSource().BookSourceDetail(ctx, model.BookSourceDetailInput{
		ID: req.ID,
	})
	if err != nil {
		return nil, gerror.Cause(err)
	}

	return &v1.BookSourceDetailRes{
		ID:             output.ID,
		BookId:         output.BookId,
		CollectWebId:   output.CollectWebId,
		CollectWebName: output.CollectWebName,
		Url:            output.Url,
		LastIndex:      int(output.LastIndex),
		Weight:         output.Weight,
		LastCollectAt:  output.LastCollectAt.String(),
		CreatedAt:      output.CreatedAt.String(),
		UpdatedAt:      output.UpdatedAt.String(),
	}, nil
}
