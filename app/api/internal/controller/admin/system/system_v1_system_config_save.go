package system

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	v1 "jwz_easy/app/api/admin/system/v1"
	"jwz_easy/app/api/internal/const/system_config"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/helper"
	"jwz_easy/app/api/internal/model/entity"
)


func (c *ControllerV1) SystemConfigSave(ctx context.Context, req *v1.SystemConfigSaveReq) (res *v1.SystemConfigSaveRes, err error) {
	adminData, err := json.Marshal(req.Admin.Params)
	if err != nil {
		return nil, err
	}
	fileData, err := json.Marshal(req.File.Params)
	if err != nil {
		return nil, err
	}
	cronData, err := json.Marshal(req.Cron.Params)
	if err != nil {
		return nil, err
	}
	bookData, err := json.Marshal(req.Book.Params)
	if err != nil {
		return nil, err
	}
	corsDoaminData, err := json.Marshal(req.CorsDoamin.Params)
	if err != nil {
		return nil, err
	}
	asyqnCfgData, err := json.Marshal(req.AsynqCfg.Params)
	if err != nil {
		return nil, err
	}
	tgRobotData, err := json.Marshal(req.TgRobot.Params)
	if err != nil {
		return nil, err
	}
	proxyData, err := json.Marshal(req.Proxy.Params)
	if err != nil {
		return nil, err
	}
	emailData, err := json.Marshal(req.Email.Params)
	if err != nil {
		return nil, err
	}

	data := map[string]string{
		system_config.Admin:      string(adminData),
		system_config.File:       string(fileData),
		system_config.Cron:       string(cronData),
		system_config.Book:       string(bookData),
		system_config.CorsDomain: string(corsDoaminData),
		system_config.Asynq:      string(asyqnCfgData),
		system_config.TGRobot:    string(tgRobotData),
		system_config.Proxy:      string(proxyData),
		system_config.Email:      string(emailData),
	}

	// 获取已有的配置
	var config []entity.SystemConfig
	err = dao.SystemConfig.Ctx(ctx).Scan(&config)
	if err != nil {
		return nil, err
	}
	alreadyKeys := helper.Iterate[entity.SystemConfig, string](config, func(sc entity.SystemConfig) string {
		return sc.Key
	})

	updateValue := []string{}
	whereKeys := []string{}
	insertValue := []string{}
	for key, value := range data {
		if slices.Contains(alreadyKeys, key) {
			updateValue = append(updateValue, fmt.Sprintf("when key='%s' then '%s'", key, value))
			whereKeys = append(whereKeys, fmt.Sprintf(`'%s'`, key))
		} else {
			insertValue = append(insertValue, fmt.Sprintf(""))
		}
	}

	sql := fmt.Sprintf(`update system_config set value = case %s end where key in (%s)`, strings.Join(updateValue, " "), strings.Join(whereKeys, ","))
	_, err = dao.SystemConfig.DB().Exec(ctx, sql)

	return nil, err
}
