package model

import (
	"github.com/gogf/gf/v2/os/gtime"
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

type BookSourceDetailInput struct {
	ID int
}

type BookSourceDetailOutput struct {
	ID             uint        `json:"id"`
	BookId         uint        `json:"book_id"`
	CollectWebName string      `json:"collect_web_name"`
	CollectWebId   uint        `json:"collect_web_id"`
	Url            string      `json:"url"`
	Weight         int         `json:"weight"`
	Chapters       []Chapter   `json:"chapters"`
	LastIndex      uint        `json:"last_index"`
	LastCollectAt  *gtime.Time `json:"last_collect_at"`
	CreatedAt      *gtime.Time `json:"created_at"`
	UpdatedAt      *gtime.Time `json:"updated_at"`
}
