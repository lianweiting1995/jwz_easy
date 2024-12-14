// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"
	"jwz_easy/app/api/internal/model"
)

type (
	ISystemConfig interface {
		Detail(ctx context.Context) (*model.SystemConfigDetailOutput, error)
	}
)

var (
	localSystemConfig ISystemConfig
)

func SystemConfig() ISystemConfig {
	if localSystemConfig == nil {
		panic("implement not found for interface ISystemConfig, forgot register?")
	}
	return localSystemConfig
}

func RegisterSystemConfig(i ISystemConfig) {
	localSystemConfig = i
}
