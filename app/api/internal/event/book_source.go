package event

import (
	"jwz_easy/app/api/internal/model"
	"time"
)

const BookSourceEvent EventType = "book_source"

type BookSourcePayload struct {
	SourceId      int
	Content       []byte
	Chapter       []model.Chapter
	LastPageIndex int    // 最后分页所在的位置
	Uri           string // 请求链接
	Date          time.Time
	BookId        uint
	LastUpdateAt  time.Time
	Cover         string // 封面图
}
