package asynq

import (
	"github.com/gogf/gf/v2/errors/gerror"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/model"
	"slices"
	"time"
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

func (s *sAsynq) QueueStates(ctx context.Context, input model.QueueStateInput) (*model.QueueStateOutput, error) {
	var states [][]*model.DailyStats
	names, err := base(ctx).Queues()
	if err != nil {
		return nil, gerror.Cause(err)
	}
	// 指定队列
	if input.Queue != "" {
		names = []string{input.Queue}
	}

	maydays := 90 // Get stats for the last 90 days.
	for _, qname := range names {
		stats, err := base(ctx).History(qname, maydays)
		if err != nil {
			return nil, gerror.Cause(err)
		}
		list := toDailyStatsList(stats)
		slices.Reverse(list)
		// 指定日期的数据展示

		if input.StartDate != "" && input.EndDate != "" {
			start, err := time.Parse(time.DateOnly, input.StartDate)
			if err != nil {
				return nil, gerror.Cause(err)
			}
			end, err := time.Parse(time.DateOnly, input.EndDate)
			if err != nil {
				return nil, gerror.Cause(err)
			}
			var returnList []*model.DailyStats
			for _, val := range list {
				curTime, err := time.Parse(time.DateOnly, val.Date)
				if err != nil {
					return nil, gerror.Cause(err)
				}
				if (curTime.After(start) || curTime.Equal(start)) && (curTime.Before(end) || curTime.Equal(end)) {
					returnList = append(returnList, val)
				}
			}
			if returnList != nil {
				states = append(states, returnList)
			}
		} else if list != nil {
			states = append(states, list)
		}
	}

	return &model.QueueStateOutput{
		States: states,
	}, nil
}
