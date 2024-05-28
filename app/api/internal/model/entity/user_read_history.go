// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// UserReadHistory is the golang structure for table user_read_history.
type UserReadHistory struct {
	Id               uint        `json:"id"                 orm:"id"                 ` //
	UserId           uint        `json:"user_id"            orm:"user_id"            ` // user.id
	BookId           uint        `json:"book_id"            orm:"book_id"            ` // book_id
	SourceId         uint        `json:"source_id"          orm:"source_id"          ` // book_source.id
	ReadUrl          string      `json:"read_url"           orm:"read_url"           ` // 阅读的采集站的链接
	ReadChapterIndex uint        `json:"read_chapter_index" orm:"read_chapter_index" ` // 阅读的章节位置
	CreatedAt        *gtime.Time `json:"created_at"         orm:"created_at"         ` //
	UpdatedAt        *gtime.Time `json:"updated_at"         orm:"updated_at"         ` //
	DeletedAt        *gtime.Time `json:"deleted_at"         orm:"deleted_at"         ` //
}
