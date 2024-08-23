package model

import "time"

type GetCacheTagInput struct {
	CacheDuration time.Duration
}

type GetCacheTagOutput struct {
	Tags []Tag
}

type Tag struct {
	ID        uint
	Name      string
	BookCount int
}
