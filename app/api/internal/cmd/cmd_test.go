package cmd_test

import (
	"github.com/hibiken/asynq"
	"testing"
)

func TestAsynq(t *testing.T) {
	opt := asynq.RedisClientOpt{
		Addr:     "127.0.0.1:6378",
		DB:       4,
		Password: "",
	}

	srv := asynq.NewServer(
		opt,
		asynq.Config{
			// Specify how many concurrent workers to use
			Concurrency: 10,
		},
	)

	mux := asynq.NewServeMux()
	//for name, handle := range job.Jobs {
	//	mux.HandleFunc(name, handle.Handle)
	//}
	client := asynq.NewClient(opt)
	defer client.Close()

	err := srv.Run(mux)
	if err != nil {
		panic(err)
	}
}
