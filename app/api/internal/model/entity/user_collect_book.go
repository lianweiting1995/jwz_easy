// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// UserCollectBook is the golang structure for table user_collect_book.
type UserCollectBook struct {
	Id                  uint        `json:"id"                     ` //
	BookId              uint64      `json:"book_id"                ` // 书籍ID
	Uid                 uint        `json:"uid"                    ` // 用户ID
	LastReadIndex       uint        `json:"last_read_index"        ` // 最后阅读的位置
	LastReadChapterName string      `json:"last_read_chapter_name" ` // 最后阅读的章节名称
	LastReadAt          *gtime.Time `json:"last_read_at"           ` // 最后阅读时间
	CreatedAt           *gtime.Time `json:"created_at"             ` //
	DeletedAt           *gtime.Time `json:"deleted_at"             ` //
}
