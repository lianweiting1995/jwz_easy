// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// BookSource is the golang structure for table book_source.
type BookSource struct {
	Id           uint        `json:"id"             ` //
	BookId       uint        `json:"book_id"        ` // book.id
	CollectWebId uint        `json:"collect_web_id" ` // book_collect_web.id
	Url          string      `json:"url"            ` // 跳转连接
	CreatedAt    *gtime.Time `json:"created_at"     ` //
	UpdatedAt    *gtime.Time `json:"updated_at"     ` //
	DeletedAt    *gtime.Time `json:"deleted_at"     ` //
}
