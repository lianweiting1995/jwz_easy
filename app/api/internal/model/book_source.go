package model

import "time"

type BookSourceUpdateWithIdInput struct {
	Id            int
	Content       []byte
	LastCollectAt time.Time
}

type GetCollectSourcesInput struct {
	BookId int
}

type GetCollectSourcesOutput struct {
	Sources []CollectSource
}

type CollectSource struct {
	Id              uint
	Url             string
	ChapterNumber   int
	LastUpdate      time.Time
	WebName         string
	Rule            string
	CustomRule      string
	LastChapterName string
	IsProxy         bool
	Content         []byte
	LastCollect     time.Time
}
