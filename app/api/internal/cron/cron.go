package cron

import (
	"context"
)

type ICron interface {
	Handle(ctx context.Context)
}
