// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Book is the golang structure for table book.
type Book struct {
	Id                uint        `json:"id"                  orm:"id"                  ` //
	AuthorId          uint        `json:"author_id"           orm:"author_id"           ` // author.id
	CollectBookId     int         `json:"collect_book_id"     orm:"collect_book_id"     ` // 采集目标在源站ID
	LastBookSourceId  uint64      `json:"last_book_source_id" orm:"last_book_source_id" ` // 最后使用的资源id:book_source.id
	Title             string      `json:"title"               orm:"title"               ` // 标题
	UserCollectNumber int         `json:"user_collect_number" orm:"user_collect_number" ` // 收藏数
	Description       string      `json:"description"         orm:"description"         ` // 简介
	Cover             string      `json:"cover"               orm:"cover"               ` // 封面
	IsFinsh           int         `json:"is_finsh"            orm:"is_finsh"            ` // 是否完结：1=完结,2=连载中,3=已断更
	AddAt             *gtime.Time `json:"add_at"              orm:"add_at"              ` // 加入时间
	LastUpdateAt      *gtime.Time `json:"last_update_at"      orm:"last_update_at"      ` // 书籍的最近更新时间
	CreatedAt         *gtime.Time `json:"created_at"          orm:"created_at"          ` //
	UpdatedAt         *gtime.Time `json:"updated_at"          orm:"updated_at"          ` //
	DeletedAt         *gtime.Time `json:"deleted_at"          orm:"deleted_at"          ` //
}
