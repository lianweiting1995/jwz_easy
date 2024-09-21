package dashboard

import (
	"context"
	"github.com/gogf/gf/v2/errors/gerror"
	"jwz_easy/app/api/internal/helper"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"

	"jwz_easy/app/api/admin/dashboard/v1"
)

func (c *ControllerV1) Visit(ctx context.Context, req *v1.VisitReq) (res *v1.VisitRes, err error) {
	output, err := service.RequestLog().AnalysisDomainCount(ctx, model.AnalysisLastDayInput{
		Day: 1,
	})
	if err != nil {
		return nil, gerror.Cause(err)
	}

	countList := helper.Iterate[model.AnalysisDomainCount, v1.Visit](output.Analysis, func(domainCount model.AnalysisDomainCount) v1.Visit {
		return v1.Visit{
			Domain:  domainCount.Domain,
			IpCount: domainCount.IPCount,
			Count:   domainCount.RequestCount,
		}
	})

	return (*v1.VisitRes)(&countList), nil
}
