package book

import (
	"context"
	"github.com/gogf/gf/v2/errors/gerror"

	"jwz_easy/app/api/admin/book/v1"
)

func (c *ControllerV1) RequestSource(ctx context.Context, req *v1.RequestSourceReq) (res *v1.RequestSourceRes, err error) {
	_, lastUpdate, chapters, err := getChapters(ctx, req.ID, req.IsForce)
	if err != nil {
		return nil, gerror.Cause(err)
	}

	return &v1.RequestSourceRes{
		LastUpdate: lastUpdate,
		Chapter:    chapters,
	}, nil
}
