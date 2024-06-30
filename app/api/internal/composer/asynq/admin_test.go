package asynq_test

import (
	"github.com/gogf/gf/v2/frame/g"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/composer/asynq"
	"os"
	"os/signal"
	"syscall"
	"testing"
)

func TestAdminServer(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	gVar, err := g.Cfg().Get(ctx, "asynq.admin")
	cfg := asynq.Config{}
	if err == nil {
		err = gVar.Scan(&cfg)
	}
	go func() {
		if err == nil {
			err = asynq.AdminServer(ctx, &cfg)
		}
		if err != nil {
			panic(err)
		}
	}()
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	cancel()
}
