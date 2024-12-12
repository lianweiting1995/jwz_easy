package job

import (
	"context"

	v1 "jwz_easy/app/api/admin/job/v1"
	"jwz_easy/app/api/internal/helper"
	"jwz_easy/app/api/internal/model/entity"
	"jwz_easy/app/api/internal/service"
)

func (c *ControllerV1) CollectWebs(ctx context.Context, req *v1.CollectWebsReq) (res *v1.CollectWebsRes, err error) {
	result, err := service.CollectWeb().GetShowCollectWebs(ctx)
	if err != nil {
		return nil, err
	}
	list := helper.Iterate[entity.CollectWeb, v1.CollectWeb](result, func(cw entity.CollectWeb) v1.CollectWeb {
		return v1.CollectWeb{
			Name: cw.Name,
			ID:   int(cw.Id),
		}
	})
	res = (*v1.CollectWebsRes)(&list)

	return res, nil
}
