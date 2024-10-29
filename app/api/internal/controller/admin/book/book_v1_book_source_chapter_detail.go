package book

import (
	"context"
	"jwz_easy/app/api/admin/book/v1"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"
)

func (c *ControllerV1) BookSourceChapterDetail(ctx context.Context, req *v1.BookSourceChapterDetailReq) (res *v1.BookSourceChapterDetailRes, err error) {

	// 从网络获取数据
	result, err := service.Collect().ContentWithSourceId(ctx, model.CollectContentWithSourceInput{
		SourceId:       req.SourceId,
		Index:          req.Index + 1,
		IsForceRefresh: true,
	})
	if err != nil {
		return nil, err
	}

	return &v1.BookSourceChapterDetailRes{
		Content: string(result.Content),
		Title:   result.Name,
	}, nil
}
