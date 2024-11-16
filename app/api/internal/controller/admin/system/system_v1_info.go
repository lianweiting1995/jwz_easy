package system

import (
	"context"

	"jwz_easy/app/api/admin/system/v1"
)

func (c *ControllerV1) Info(ctx context.Context, req *v1.InfoReq) (res *v1.InfoRes, err error) {
	return &v1.InfoRes{
		UserName: "admin",
	}, nil
}
