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
	IBlackIp interface {
		// CheckBlackList 检测IP黑名单
		CheckBlackList(ctx context.Context, input model.CheckBlackListInput) bool
	}
)

var (
	localBlackIp IBlackIp
)

func BlackIp() IBlackIp {
	if localBlackIp == nil {
		panic("implement not found for interface IBlackIp, forgot register?")
	}
	return localBlackIp
}

func RegisterBlackIp(i IBlackIp) {
	localBlackIp = i
}
