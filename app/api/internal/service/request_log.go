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
	IRequestLog interface {
		// RequestLogSave 保存请求IP
		RequestLogSave(ctx context.Context, input model.RequestLogSaveInput) (*model.RequestLogSaveOutput, error)
		// AnalysisLastDayWithDomain 统计临近最后指定天数的访问数据
		AnalysisLastDayWithDomain(ctx context.Context, input model.AnalysisLastDayInput) (*model.AnalysisLastDayWithDomainOutput, error)
		AnalysisLastDayWithIp(ctx context.Context, input model.AnalysisLastDayInput) (*model.AnalysisLastDayWithIpOutput, error)
	}
)

var (
	localRequestLog IRequestLog
)

func RequestLog() IRequestLog {
	if localRequestLog == nil {
		panic("implement not found for interface IRequestLog, forgot register?")
	}
	return localRequestLog
}

func RegisterRequestLog(i IRequestLog) {
	localRequestLog = i
}
