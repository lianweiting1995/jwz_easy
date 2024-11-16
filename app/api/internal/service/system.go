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
	ISystemUi interface {
		// GetConfig 获取配置数据
		GetConfig(ctx context.Context, input model.GetConfigInput) (*model.GetConfigOutput, error)
	}
)

var (
	localSystemUi ISystemUi
)

func SystemUi() ISystemUi {
	if localSystemUi == nil {
		panic("implement not found for interface ISystemUi, forgot register?")
	}
	return localSystemUi
}

func RegisterSystemUi(i ISystemUi) {
	localSystemUi = i
}
