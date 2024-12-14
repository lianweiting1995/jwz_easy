package system

import (
	"context"

	v1 "jwz_easy/app/api/admin/system/v1"
	"jwz_easy/app/api/internal/service"
)

func (c *ControllerV1) SystemConfig(ctx context.Context, req *v1.SystemConfigReq) (res *v1.SystemConfigRes, err error) {
	output, err := service.SystemConfig().Detail(ctx)
	if err != nil {
		return nil, err
	}
	return &v1.SystemConfigRes{
		Admin:      output.Admin,
		File:       output.File,
		Cron:       output.Cron,
		Book:       output.Book,
		CorsDoamin: output.CorsDoamin,
		AsynqCfg:   output.AsynqCfg,
		TgRobot:    output.TgRobot,
		Proxy:      output.Proxy,
		Email:      output.Email,
	}, nil
}
