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
	ICollectBookAnalysis interface {
		AnalysisWithCache(ctx context.Context, input model.CollectBookAnalysisInput) error
		SaveBookAnalysis(ctx context.Context, input model.SaveCollectBookAnalysisInput) error
		UpdateBookAnalysisWithDate(ctx context.Context, input model.UpdateBookAnalysisWithDateInput) (*model.UpdateBookAnalysisWithDateOutput, error)
		UpdateBookAnalysisWithDay(ctx context.Context, input model.UpdateBookAnalysisWithDayInput) (*model.UpdateBookAnalysisWithDayOutput, error)
	}
)

var (
	localCollectBookAnalysis ICollectBookAnalysis
)

func CollectBookAnalysis() ICollectBookAnalysis {
	if localCollectBookAnalysis == nil {
		panic("implement not found for interface ICollectBookAnalysis, forgot register?")
	}
	return localCollectBookAnalysis
}

func RegisterCollectBookAnalysis(i ICollectBookAnalysis) {
	localCollectBookAnalysis = i
}
