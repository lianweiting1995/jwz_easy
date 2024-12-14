package v1

import (
	"jwz_easy/app/api/internal/model"

	"github.com/gogf/gf/v2/frame/g"
)

type SystemConfigReq struct {
	g.Meta `path:"/system/config" method:"get" tag:"System,Config" description:"获取配置信息"`
}

type SystemConfigRes struct {
	Admin      model.DetailItem[model.AdminConfig]   `json:"admin"`
	File       model.DetailItem[model.FileConfig]    `json:"file"`
	Cron       model.DetailItem[model.CronConfig]    `json:"cron"`
	Book       model.DetailItem[model.BookConfig]    `json:"book"`
	CorsDoamin model.DetailItem[[]string]            `json:"cors_domains"`
	AsynqCfg   model.DetailItem[model.AsynqCfg]      `json:"asynq_cfg"`
	TgRobot    model.DetailItem[model.TGRobotConfig] `json:"tg_robot"`
	Proxy      model.DetailItem[model.ProxyConfig]   `json:"proxy"`
	Email      model.DetailItem[model.EmailConfig]   `json:"email"`
}

type SystemConfigSaveReq struct {
	g.Meta     `path:"/system/config" method:"post" tag:"System,Config" description:"保存配置"`
	Admin      model.DetailItem[model.AdminConfig]   `p:"admin"`
	File       model.DetailItem[model.FileConfig]    `p:"file"`
	Cron       model.DetailItem[model.CronConfig]    `p:"cron"`
	Book       model.DetailItem[model.BookConfig]    `p:"book"`
	CorsDoamin model.DetailItem[[]string]            `p:"cors_domains"`
	AsynqCfg   model.DetailItem[model.AsynqCfg]      `p:"asynq_cfg"`
	TgRobot    model.DetailItem[model.TGRobotConfig] `p:"tg_robot"`
	Proxy      model.DetailItem[model.ProxyConfig]   `p:"proxy"`
	Email      model.DetailItem[model.EmailConfig]   `p:"email"`
}

type SystemConfigSaveRes struct{}
