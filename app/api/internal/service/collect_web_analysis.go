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
	ICollectWebAnalysis interface {
		SaveRequestAnalysis(ctx context.Context, input model.SaveRequestAnalysisInput) error
		AnalysisRequestResultWithCache(ctx context.Context, input model.AnalysisRequestResultInput) error
		AnalysisCollectWebWithDay(ctx context.Context, input *model.AnalysisCollectWebWithDayInput) (*model.AnalysisCollectWebWithDayOutput, error)
	}
)

var (
	localCollectWebAnalysis ICollectWebAnalysis
)

func CollectWebAnalysis() ICollectWebAnalysis {
	if localCollectWebAnalysis == nil {
		panic("implement not found for interface ICollectWebAnalysis, forgot register?")
	}
	return localCollectWebAnalysis
}

func RegisterCollectWebAnalysis(i ICollectWebAnalysis) {
	localCollectWebAnalysis = i
}
