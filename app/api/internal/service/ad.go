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
	IAd interface {
		List(ctx context.Context, input model.AdInput) (*model.AdOutput, error)
	}
)

var (
	localAd IAd
)

func Ad() IAd {
	if localAd == nil {
		panic("implement not found for interface IAd, forgot register?")
	}
	return localAd
}

func RegisterAd(i IAd) {
	localAd = i
}
