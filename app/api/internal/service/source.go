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
	ISource interface {
		// Download 下载资源
		Download(ctx context.Context, input model.DownloadInput) (*model.DownloadOutput, error)
	}
)

var (
	localSource ISource
)

func Source() ISource {
	if localSource == nil {
		panic("implement not found for interface ISource, forgot register?")
	}
	return localSource
}

func RegisterSource(i ISource) {
	localSource = i
}
