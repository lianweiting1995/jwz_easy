package book

import (
	"context"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"
	"net/url"

	"jwz_easy/app/api/api/book/v1"
)

func (c *ControllerV1) Content(ctx context.Context, req *v1.ContentReq) (res *v1.ContentRes, err error) {
	u, err := url.Parse(req.SourceUrl)
	if err != nil {
		return nil, gerror.NewCode(gcode.CodeOperationFailed, err.Error())
	}

	_, err = service.CollectWeb().DetailWithDomain(ctx, model.CollectWebDetailInput{
		Domain: u.Hostname(),
	})

	if err != nil {
		return nil, gerror.NewCode(gcode.CodeOperationFailed, err.Error())
	}

	// 去获取数据

	// 录入数据

	// 事件记录日志

	return nil, nil
}
