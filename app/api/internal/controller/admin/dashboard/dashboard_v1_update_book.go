package dashboard

import (
	"context"
	"github.com/gogf/gf/v2/errors/gerror"
	"jwz_easy/app/api/internal/helper"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"

	"jwz_easy/app/api/admin/dashboard/v1"
)

func (c *ControllerV1) UpdateBook(ctx context.Context, req *v1.UpdateBookReq) (res *v1.UpdateBookRes, err error) {
	output, err := service.CollectBookAnalysis().UpdateBookAnalysisWithDay(ctx, model.UpdateBookAnalysisWithDayInput{
		Day: 7,
	})
	if err != nil {
		return nil, gerror.Cause(err)
	}

	result := helper.Iterate[model.UpdateBookAnalysis, v1.Data](output.Analysis, func(analysis model.UpdateBookAnalysis) v1.Data {
		return v1.Data{
			Date:  analysis.Date,
			Value: analysis.Count,
		}
	})

	return (*v1.UpdateBookRes)(&result), nil
}
