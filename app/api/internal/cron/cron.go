package cron

import (
	"context"
)

type ICron interface {
	Handle(ctx context.Context)
	SetName(name string)
}

type Config struct {
	name string
}

func (c *Config) Name() string {
	return c.name
}

func (c *Config) SetName(name string) {
	c.name = name
}
