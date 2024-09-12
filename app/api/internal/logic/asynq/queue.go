package asynq

import (
	"github.com/gogf/gf/v2/errors/gerror"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/model"
	"slices"
)

func (s *sAsynq) Queues(ctx context.Context) ([]*model.QueueStateSnapshot, error) {
	names, err := base(ctx).Queues()
	if err != nil {
		return nil, gerror.Cause(err)
	}

	snapshots := make([]*model.QueueStateSnapshot, len(names))
	for i, qname := range names {
		info, err := base(ctx).GetQueueInfo(qname)
		if err != nil {
			return nil, gerror.Cause(err)
		}
		snapshots[i] = toQueueStateSnapshot(info)
	}

	return snapshots, nil
}

func (s *sAsynq) QueueInfo(ctx context.Context, input model.QueueInput) (*model.QueueInfoOutput, error) {
	qinfo, err := base(ctx).GetQueueInfo(input.Queue)
	if err != nil {
		return nil, gerror.Cause(err)
	}
	current := toQueueStateSnapshot(qinfo)
	data, err := base(ctx).History(input.Queue, 10)
	if err != nil {
		return nil, gerror.Cause(err)
	}
	var dailStats []*model.DailyStats
	for _, s := range data {
		dailStats = append(dailStats, toDailyStats(s))
	}

	return &model.QueueInfoOutput{
		Current: current,
		History: dailStats,
	}, nil
}

func (s *sAsynq) QueueCon(ctx context.Context, input model.QueueInput) error {
	var err error

	switch input.Con {
	case model.QueueDel: // 删除队列
		err = base(ctx).DeleteQueue(input.Queue, false)
	case model.QueuePause: // 暂停队列
		err = base(ctx).PauseQueue(input.Queue)
	case model.QueueResume: // 恢复队列执行
		err = base(ctx).UnpauseQueue(input.Queue)
	}

	return gerror.Cause(err)
}

func (s *sAsynq) QueueStates(ctx context.Context) (*model.QueueStateOutput, error) {
	var states [][]*model.DailyStats
	names, err := base(ctx).Queues()
	if err != nil {
		return nil, gerror.Cause(err)
	}
	maydays := 90 // Get stats for the last 90 days.
	for _, qname := range names {
		stats, err := base(ctx).History(qname, maydays)
		if err != nil {
			return nil, gerror.Cause(err)
		}
		list := toDailyStatsList(stats)
		slices.Reverse(list)
		states = append(states, list)
	}

	return &model.QueueStateOutput{
		States: states,
	}, nil
}
