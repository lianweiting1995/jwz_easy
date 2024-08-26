package model

import (
	"time"
)

type BookSourceUpdateWithIdInput struct {
	Id            int
	LastCollectAt time.Time
	Chapter       []Chapter
	LastPageIndex int       // 检索的最后章节分页位置
	LastUrl       string    // 最后采集的链接
	LastUpdateAt  time.Time // 书籍最后的更新时间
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
