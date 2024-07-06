// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// BookRecommend is the golang structure for table book_recommend.
type BookRecommend struct {
	Id        uint        `json:"id"         orm:"id"         ` // ID
	BookId    uint        `json:"book_id"    orm:"book_id"    ` // 书籍ID
	Weight    uint        `json:"weight"     orm:"weight"     ` // 权重
	CreatedAt *gtime.Time `json:"created_at" orm:"created_at" ` //
	UpdatedAt *gtime.Time `json:"updated_at" orm:"updated_at" ` //
}
