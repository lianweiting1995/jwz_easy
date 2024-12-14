package system

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"jwz_easy/app/api/internal/const/system_config"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/entity"
	"jwz_easy/app/api/internal/service"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
)

func init() {
	service.RegisterSystemConfig(New())
}

type sSystemConfig struct{}

func New() service.ISystemConfig {
	return &sSystemConfig{}
}

func (s *sSystemConfig) Detail(ctx context.Context) (*model.SystemConfigDetailOutput, error) {
	var configs []entity.SystemConfig
	err := dao.SystemConfig.Ctx(ctx).Cache(gdb.CacheOption{
		Name:     "system_config",
		Duration: 10 * time.Minute,
	}).Scan(&configs)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	output := &model.SystemConfigDetailOutput{}

	for _, val := range configs {
		var err error
		switch val.Key {
		case system_config.Admin:
			err = json.Unmarshal([]byte(val.Value), &output.Admin.Params)
			output.Admin.Desc = val.Desc
		case system_config.File:
			err = json.Unmarshal([]byte(val.Value), &output.File.Params)
			output.File.Desc = val.Desc
		case system_config.Cron:
			err = json.Unmarshal([]byte(val.Value), &output.Cron.Params)
			output.Cron.Desc = val.Desc
		case system_config.CorsDomain:
			err = json.Unmarshal([]byte(val.Value), &output.CorsDoamin.Params)
			output.CorsDoamin.Desc = val.Desc
		case system_config.Book:
			err = json.Unmarshal([]byte(val.Value), &output.Book.Params)
			output.Book.Desc = val.Desc
		case system_config.Asynq:
			err = json.Unmarshal([]byte(val.Value), &output.AsynqCfg.Params)
			output.AsynqCfg.Desc = val.Desc
		case system_config.TGRobot:
			err = json.Unmarshal([]byte(val.Value), &output.TgRobot.Params)
			output.TgRobot.Desc = val.Desc
		case system_config.Proxy:
			err = json.Unmarshal([]byte(val.Value), &output.Proxy.Params)
			output.Proxy.Desc = val.Desc
		case system_config.Email:
			err = json.Unmarshal([]byte(val.Value), &output.Email.Params)
			output.Email.Desc = val.Desc

		}
		if err != nil {
			return nil, err
		}
	}

	return output, nil
}
