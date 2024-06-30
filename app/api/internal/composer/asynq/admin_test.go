package asynq_test

import (
	"jwz_easy/app/api/internal/composer/asynq"
	"testing"
)

func TestAdminServer(t *testing.T) {
	cfg := &asynq.Config{
		Port:          9876,
		RedisAddr:     "127.0.0.1:6378",
		RedisDB:       1,
		RedisPassword: "HyXPPGyKgz8J",
	}
	err := asynq.AdminServer(cfg)
	if err != nil {
		panic(err)
	}
}
