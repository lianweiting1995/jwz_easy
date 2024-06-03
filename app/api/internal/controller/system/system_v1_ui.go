package system

import (
	"context"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"jwz_easy/app/api/api/system/v1"
)

func (c *ControllerV1) Ui(ctx context.Context, req *v1.UiReq) (res *v1.UiRes, err error) {
	limit := req.Limit
	if limit == 0 || limit > 10 {
		limit = 10
	}

	result, err := service.SystemUi().GetConfig(ctx, model.GetConfigInput{
		Limit: limit,
	})
	if err != nil {
		return nil, gerror.NewCode(gcode.CodeOperationFailed, err.Error())
	}

	var indexIcons []v1.IndexIcon

	for _, val := range result.IndexIcons {
		indexIcons = append(indexIcons, v1.IndexIcon{
			Img:   val.Icon,
			Url:   val.Url,
			Title: val.Title,
		})
	}

	return &v1.UiRes{
		IndexIcons: indexIcons,
	}, nil
}
