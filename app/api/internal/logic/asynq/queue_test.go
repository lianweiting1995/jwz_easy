package asynq_test

import (
	"fmt"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/logic/asynq"
	"jwz_easy/app/api/internal/model"
	"testing"

	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
)

func TestSAsynq_Queues(t *testing.T) {
	ctx := context.Background()
	s := asynq.New()
	result, err := s.Queues(ctx)

	if err != nil {
		panic(err)
	}

	fmt.Println(result)
}

func TestSAsynq_QueueState(t *testing.T) {
	ctx := context.Background()
	s := asynq.New()
	output, err := s.QueueStates(ctx, model.QueueStateInput{
		StartDate: "2024-06-29",
		EndDate:   "2024-07-19",
	})
	if err != nil {
		panic(err)
	}
	fmt.Printf("%+v", output)
}

func TestSAsynq_TaskList(t *testing.T) {
	ctx := context.Background()
	s := asynq.New()
	output, err := s.TaskList(ctx, model.TaskListInput{
		Page:     1,
		PageSize: 3,
		Queue:    "job:download_content",
		State:    model.TaskStateActive,
	})

	if err != nil {
		panic(err)
	}
	fmt.Printf("%+v", output.Tasks)
}
