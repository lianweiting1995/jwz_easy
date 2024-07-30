// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// BookFeedback is the golang structure of table book_feedback for DAO operations like Where/Data.
type BookFeedback struct {
	g.Meta     `orm:"table:book_feedback, do:true"`
	Id         interface{} //
	Ip         interface{} //
	Uid        interface{} //
	Content    interface{} // 反馈内容
	HandleBack interface{} // 处理备注
	Status     interface{} // 处理状态：1=待处理,2=已处理,3=暂不处理
	BookId     interface{} // 关联的书籍ID
	CreatedAt  *gtime.Time //
	UpdatedAt  *gtime.Time //
}
