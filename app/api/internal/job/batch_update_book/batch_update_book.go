package batch_update_book

import (
	"encoding/json"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/composer/queue"
	"jwz_easy/app/api/internal/job"
	"jwz_easy/app/api/internal/job/update_book"
)

var BatchUpdateBookJobName = "job:batch_update_book"

type BatchUpdateBookJob struct {
}

func (b BatchUpdateBookJob) Exec(ctx context.Context, data []byte) error {
	var payload BatchUpdateBookPayload
	err := json.Unmarshal(data, &payload)
	if err != nil {
		return err
	}

	q := queue.NewQueue()
	if payload.Ids != nil && len(payload.Ids) > 0 {
		for _, i := range payload.Ids {
			err = q.SendJob(ctx, update_book.UpdateBookJobName, update_book.UpdateBookPayload{
				BookId: i,
			})
			if err != nil {
				return err
			}
		}
	} else {
		for i := payload.StartId; i <= payload.EndId; i++ {
			err = q.SendJob(ctx, update_book.UpdateBookJobName, update_book.UpdateBookPayload{
				BookId: i,
			})
			if err != nil {
				return err
			}
		}
	}

	return nil
}

func NewIBatchUpdateBookJob() job.IHandle {
	return BatchUpdateBookJob{}
}

type BatchUpdateBookPayload struct {
	StartId uint   `json:"start_id"`
	EndId   uint   `json:"end_id"`
	Ids     []uint `json:"ids"`
}
