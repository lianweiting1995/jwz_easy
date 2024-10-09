package book

import (
	"context"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"

	"github.com/gogf/gf/v2/errors/gerror"

	"jwz_easy/app/api/admin/book/v1"
)

func (c *ControllerV1) BookSourceChapterDetail(ctx context.Context, req *v1.BookSourceChapterDetailReq) (res *v1.BookSourceChapterDetailRes, err error) {

	// 从网络获取数据
	result, err := service.Collect().ContentWithSourceId(ctx, model.CollectContentWithSourceInput{
		SourceId:       req.SourceId,
		Index:          req.Index + 1,
		IsForceRefresh: true,
	})
	if err != nil {
		return nil, gerror.Cause(err)
	}

	return &v1.BookSourceChapterDetailRes{
		Content: string(result.Content),
		Title:   result.Name,
	}, nil
}
