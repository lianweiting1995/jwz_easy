package asynq

import (
	"context"
	"jwz_easy/app/api/admin/asynq/v1"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"
)

func (c *ControllerV1) QueueStats(ctx context.Context, req *v1.QueueStatsReq) (res *v1.QueueStatsRes, err error) {
	output, err := service.Asynq().QueueStates(ctx, model.QueueStateInput{
		StartDate: req.StartDate,
		EndDate:   req.EndDate,
		Queue:     req.Queue,
	})
	if err != nil {
		return nil, err
	}

	return (*v1.QueueStatsRes)(&output.States), nil
}
