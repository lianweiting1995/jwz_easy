// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// BookFeedback is the golang structure for table book_feedback.
type BookFeedback struct {
	Id         uint        `json:"id"          orm:"id"          ` //
	Ip         string      `json:"ip"          orm:"ip"          ` //
	Uid        uint        `json:"uid"         orm:"uid"         ` //
	Content    string      `json:"content"     orm:"content"     ` // 反馈内容
	HandleBack string      `json:"handle_back" orm:"handle_back" ` // 处理备注
	Status     int         `json:"status"      orm:"status"      ` // 处理状态：1=待处理,2=已处理,3=暂不处理
	BookId     uint        `json:"book_id"     orm:"book_id"     ` // 关联的书籍ID
	CreatedAt  *gtime.Time `json:"created_at"  orm:"created_at"  ` //
	UpdatedAt  *gtime.Time `json:"updated_at"  orm:"updated_at"  ` //
}
