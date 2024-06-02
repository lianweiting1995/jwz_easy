// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"jwz_easy/app/api/internal/model"

	"golang.org/x/net/context"
)

type (
	ICollectWeb interface {
		// DetailWithDomain 根据域名获取详情
		DetailWithDomain(ctx context.Context, input model.CollectWebDetailInput) (*model.CollectWebDetailOutput, error)
		DetailWithId(ctx context.Context, input model.CollectWebDetailInput) (*model.CollectWebDetailOutput, error)
	}
)

var (
	localCollectWeb ICollectWeb
)

func CollectWeb() ICollectWeb {
	if localCollectWeb == nil {
		panic("implement not found for interface ICollectWeb, forgot register?")
	}
	return localCollectWeb
}

func RegisterCollectWeb(i ICollectWeb) {
	localCollectWeb = i
}
