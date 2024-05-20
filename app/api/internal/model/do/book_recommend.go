// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// BookRecommend is the golang structure of table book_recommend for DAO operations like Where/Data.
type BookRecommend struct {
	g.Meta    `orm:"table:book_recommend, do:true"`
	Id        interface{} // ID
	BookId    interface{} // 书籍ID
	Weight    interface{} // 权重
	CreatedAt *gtime.Time //
	UpdatedAt *gtime.Time //
}
