package dashboard

import (
	"context"
	"github.com/gogf/gf/v2/errors/gerror"
	"jwz_easy/app/api/admin/dashboard/v1"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"
)

func (c *ControllerV1) Dashboard(ctx context.Context, req *v1.DashboardReq) (res *v1.DashboardRes, err error) {
	domainOutput, err := service.RequestLog().AnalysisLastDayWithDomain(ctx, model.AnalysisLastDayInput{
		Day: 7,
	})
	if err != nil {
		return nil, gerror.Cause(err)
	}
	var domain []v1.Data
	for d, val := range domainOutput.RequestAnalysis {
		for date, count := range val {
			domain = append(domain, v1.Data{
				Type:  string(d),
				Date:  string(date),
				Value: count,
			})
		}
	}

	ipOutput, err := service.RequestLog().AnalysisLastDayWithIp(ctx, model.AnalysisLastDayInput{
		Day: 7,
	})
	if err != nil {
		return nil, gerror.Cause(err)
	}
	var ip []v1.Data
	for i, val := range ipOutput.RequestAnalysis {
		for date, count := range val {
			ip = append(ip, v1.Data{
				Type:  string(i),
				Date:  string(date),
				Value: count,
			})
		}
	}

	requestLogOutput, err := service.BookLog().AnalysisBookLog(ctx, model.AnalysisBookLogInput{
		Day: 7,
	})
	if err != nil {
		return nil, gerror.Cause(err)
	}
	var bookLogs []v1.Data
	for bookName, val := range requestLogOutput.List {
		for date, number := range val {
			bookLogs = append(bookLogs, v1.Data{
				Type:  string(bookName),
				Date:  string(date),
				Value: number,
			})
		}
	}

	return &v1.DashboardRes{
		DomainAnalysis:   domain,
		IpAnalysis:       ip,
		BookReadAnalysis: bookLogs,
	}, nil
}
