package book

import (
	"context"
	"jwz_easy/app/api/admin/book/v1"
)

func (c *ControllerV1) RequestSource(ctx context.Context, req *v1.RequestSourceReq) (res *v1.RequestSourceRes, err error) {
	_, lastUpdate, chapters, err := getChapters(ctx, req.ID, req.IsForce)
	if err != nil {
		return nil, err
	}

	return &v1.RequestSourceRes{
		LastUpdate: lastUpdate,
		Chapter:    chapters,
	}, nil
}
