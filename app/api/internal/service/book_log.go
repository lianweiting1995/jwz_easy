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
	IBookLog interface {
		Save(ctx context.Context, input model.BookLogInput) error
		AnalysisBookLog(ctx context.Context, input model.AnalysisBookLogInput) (*model.AnalysisBookLogOutput, error)
		// ReadRankListWithPv 根据阅读数排行
		ReadRankListWithPv(ctx context.Context, input model.ReadRankListWithPvInput) (*model.ReadRankListOutput, error)
	}
)

var (
	localBookLog IBookLog
)

func BookLog() IBookLog {
	if localBookLog == nil {
		panic("implement not found for interface IBookLog, forgot register?")
	}
	return localBookLog
}

func RegisterBookLog(i IBookLog) {
	localBookLog = i
}
