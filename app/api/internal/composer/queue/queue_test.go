package queue_test

import (
	"context"
	"encoding/json"
	"jwz_easy/app/api/internal/composer/queue"
	"jwz_easy/app/api/internal/job"
	"testing"
	"time"
)

func TestQueue_SendJob(t *testing.T) {
	ctx := context.TODO()
	q := queue.NewQueue()
	payload := job.DemoPayload{
		Out: time.Now().String(),
	}
	data, err := json.Marshal(payload)
	if err != nil {
		panic(err)
	}

	err = q.SendJob(ctx, job.DemoJobName, data)
	if err != nil {
		panic(err)
	}
}

func TestQueue_SendDelayJob(t *testing.T) {
	ctx := context.TODO()
	q := queue.NewQueue()
	payload := job.DemoPayload{
		Out: time.Now().String(),
	}
	data, err := json.Marshal(payload)
	if err != nil {
		panic(err)
	}

	err = q.SendDelayJob(ctx, job.DemoJobName, data, time.Second*2)
	if err != nil {
		panic(err)
	}
}
