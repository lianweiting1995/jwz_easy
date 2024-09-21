package dashboard

import (
	"context"
	"jwz_easy/app/api/internal/helper"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/entity"
	"jwz_easy/app/api/internal/service"

	"github.com/gogf/gf/v2/errors/gerror"

	"jwz_easy/app/api/admin/dashboard/v1"
)

func (c *ControllerV1) CollectWebAnalysis(ctx context.Context, req *v1.CollectWebAnalysisReq) (res *v1.CollectWebAnalysisRes, err error) {

	analysisCollectWebOutput, err := service.CollectWebAnalysis().
		AnalysisCollectWebWithDay(ctx, &model.AnalysisCollectWebWithDayInput{
			Day: 7,
		})
	if err != nil {
		return nil, gerror.Cause(err)
	}

	collectWebs, err := service.CollectWeb().GetShowCollectWebs(ctx)
	if err != nil {
		return nil, gerror.Cause(err)
	}
	collectWebMap := helper.Map[entity.CollectWeb, int, string](collectWebs, func(item entity.CollectWeb, result map[int]string) {
		result[int(item.Id)] = item.Name
	})

	var (
		result []v1.CollectWeb
	)
	for cwId, value := range analysisCollectWebOutput.Analysis {
		if cw, ok := collectWebMap[cwId]; ok {
			for d, countVal := range value {
				result = append(result, v1.CollectWeb{
					Date:       d,
					CollectWeb: cw,
					Total:      countVal.Count,
					Failed:     countVal.Failed,
				})
			}
		}
	}

	return (*v1.CollectWebAnalysisRes)(&result), nil
}
