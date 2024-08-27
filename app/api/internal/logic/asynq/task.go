package asynq

import (
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/hibiken/asynq"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/model"
	"sync"
)

func (s *sAsynq) TaskList(ctx context.Context, input model.TaskListInput) (*model.TaskListOutput, error) {
	var (
		tasks []*asynq.TaskInfo
		err   error
	)
	switch input.State {
	case model.TaskStateActive:
		tasks, err = base(ctx).ListActiveTasks(input.Queue, asynq.PageSize(input.PageSize), asynq.Page(input.Page))
	case model.TaskStateArchived:
		tasks, err = base(ctx).ListArchivedTasks(input.Queue, asynq.PageSize(input.PageSize), asynq.Page(input.Page))
	case model.TaskStateAggregating:
		tasks, err = base(ctx).ListAggregatingTasks(input.Queue, input.Group, asynq.PageSize(input.PageSize), asynq.Page(input.Page))
	case model.TaskStateCompleted:
		tasks, err = base(ctx).ListCompletedTasks(input.Queue, asynq.PageSize(input.PageSize), asynq.Page(input.Page))
	case model.TaskStatePending:
		tasks, err = base(ctx).ListPendingTasks(input.Queue, asynq.PageSize(input.PageSize), asynq.Page(input.Page))
	case model.TaskStateRetry:
		tasks, err = base(ctx).ListRetryTasks(input.Queue, asynq.PageSize(input.PageSize), asynq.Page(input.Page))
	case model.TaskStateScheduled:
		tasks, err = base(ctx).ListScheduledTasks(input.Queue, asynq.PageSize(input.PageSize), asynq.Page(input.Page))
	}

	return &model.TaskListOutput{
		Tasks: tasks,
	}, gerror.Cause(err)
}

func (s *sAsynq) TaskDelete(ctx context.Context, input model.TaskInput) error {
	return gerror.Cause(base(ctx).DeleteTask(input.Queue, input.TaskId))
}

func (s *sAsynq) TaskDeleteAll(ctx context.Context, input model.TaskInput) error {
	var err error
	switch input.State {
	case model.TaskStateArchived:
		_, err = base(ctx).DeleteAllArchivedTasks(input.Queue)
	case model.TaskStateAggregating:
		_, err = base(ctx).DeleteAllAggregatingTasks(input.Queue, input.Group)
	case model.TaskStateCompleted:
		_, err = base(ctx).DeleteAllCompletedTasks(input.Queue)
	case model.TaskStatePending:
		_, err = base(ctx).DeleteAllPendingTasks(input.Queue)
	case model.TaskStateRetry:
		_, err = base(ctx).DeleteAllRetryTasks(input.Queue)
	case model.TaskStateScheduled:
		_, err = base(ctx).DeleteAllScheduledTasks(input.Queue)
	}

	return gerror.Cause(err)
}

func (s *sAsynq) TaskBatchDelete(ctx context.Context, input model.TaskBatchInput) error {
	for _, taskId := range input.TaskIds {
		err := s.TaskDelete(ctx, model.TaskInput{
			Queue:  input.Queue,
			TaskId: taskId,
			Group:  input.Group,
			State:  input.State,
		})
		if err != nil {
			return gerror.Cause(err)
		}
	}

	return nil
}

func (s *sAsynq) TaskRun(ctx context.Context, input model.TaskInput) error {
	return gerror.Cause(base(ctx).RunTask(input.Queue, input.TaskId))
}

func (s *sAsynq) TaskRunAll(ctx context.Context, input model.TaskInput) error {
	var err error
	switch input.State {
	case model.TaskStateArchived:
		_, err = base(ctx).RunAllArchivedTasks(input.Queue)
	case model.TaskStateAggregating:
		_, err = base(ctx).RunAllAggregatingTasks(input.Queue, input.Group)
	case model.TaskStateRetry:
		_, err = base(ctx).RunAllRetryTasks(input.Queue)
	case model.TaskStateScheduled:
		_, err = base(ctx).RunAllScheduledTasks(input.Queue)
	}

	return gerror.Cause(err)
}

func (s *sAsynq) TaskBatchRun(ctx context.Context, input model.TaskBatchInput) error {
	for _, taskId := range input.TaskIds {
		err := s.TaskRun(ctx, model.TaskInput{
			Queue:  input.Queue,
			TaskId: taskId,
			Group:  input.Group,
			State:  input.State,
		})
		if err != nil {
			return gerror.Cause(err)
		}
	}

	return nil
}

func (s *sAsynq) TaskArchive(ctx context.Context, input model.TaskInput) error {
	return gerror.Cause(base(ctx).ArchiveTask(input.Queue, input.TaskId))
}

func (s *sAsynq) TaskArchiveAll(ctx context.Context, input model.TaskInput) error {
	var err error
	switch input.State {
	case model.TaskStateAggregating:
		_, err = base(ctx).ArchiveAllAggregatingTasks(input.Queue, input.Group)
	case model.TaskStatePending:
		_, err = base(ctx).ArchiveAllPendingTasks(input.Queue)
	case model.TaskStateRetry:
		_, err = base(ctx).ArchiveAllRetryTasks(input.Queue)
	case model.TaskStateScheduled:
		_, err = base(ctx).ArchiveAllScheduledTasks(input.Queue)
	}

	return gerror.Cause(err)
}

func (s *sAsynq) TaskBatchArchive(ctx context.Context, input model.TaskBatchInput) error {
	for _, taskId := range input.TaskIds {
		err := s.TaskArchive(ctx, model.TaskInput{
			Queue:  input.Queue,
			TaskId: taskId,
			Group:  input.Group,
			State:  input.State,
		})
		if err != nil {
			return gerror.Cause(err)
		}
	}

	return nil
}

func (s *sAsynq) TaskCancel(ctx context.Context, input model.TaskInput) error {
	return gerror.Cause(base(ctx).CancelProcessing(input.TaskId))
}

func (s *sAsynq) TaskCancelAll(ctx context.Context, input model.TaskInput) error {
	page := 1
	pageSize := 100
	for {
		output, err := s.TaskList(ctx, model.TaskListInput{
			State:    model.TaskStateActive,
			Page:     page,
			PageSize: pageSize,
		})
		if err != nil {
			return gerror.Cause(err)
		}

		wg := sync.WaitGroup{}

		for _, task := range output.Tasks {
			wg.Add(1)
			go func(task *asynq.TaskInfo) {
				defer wg.Done()
				curErr := s.TaskCancel(ctx, model.TaskInput{
					TaskId: task.ID,
				})
				if err == nil && curErr != nil {
					err = curErr
				}
			}(task)
		}
		wg.Wait()

		if err != nil {
			return gerror.Cause(err)
		}

		if len(output.Tasks) < pageSize {
			break
		}

		page++
	}

	return nil
}

func (s *sAsynq) TaskBatchCancel(ctx context.Context, input model.TaskBatchInput) error {
	for _, taskId := range input.TaskIds {
		err := s.TaskCancel(ctx, model.TaskInput{
			Queue:  input.Queue,
			TaskId: taskId,
		})
		if err != nil {
			return gerror.Cause(err)
		}
	}

	return nil
}
