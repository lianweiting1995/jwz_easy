// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// UserCollectBook is the golang structure for table user_collect_book.
type UserCollectBook struct {
	Id                  uint        `json:"id"                     orm:"id"                     ` //
	BookId              uint64      `json:"book_id"                orm:"book_id"                ` // 书籍ID
	Uid                 uint        `json:"uid"                    orm:"uid"                    ` // 用户ID
	LastReadIndex       uint        `json:"last_read_index"        orm:"last_read_index"        ` // 最后阅读的位置
	LastReadChapterName string      `json:"last_read_chapter_name" orm:"last_read_chapter_name" ` // 最后阅读的章节名称
	LastReadAt          *gtime.Time `json:"last_read_at"           orm:"last_read_at"           ` // 最后阅读时间
	CreatedAt           *gtime.Time `json:"created_at"             orm:"created_at"             ` //
	DeletedAt           *gtime.Time `json:"deleted_at"             orm:"deleted_at"             ` //
}
