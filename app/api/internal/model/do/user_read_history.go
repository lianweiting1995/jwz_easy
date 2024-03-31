// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// UserReadHistory is the golang structure of table user_read_history for DAO operations like Where/Data.
type UserReadHistory struct {
	g.Meta           `orm:"table:user_read_history, do:true"`
	Id               interface{} //
	UserId           interface{} // user.id
	BookId           interface{} // book_id
	SourceId         interface{} // book_source.id
	ReadUrl          interface{} // 阅读的采集站的链接
	ReadChapterIndex interface{} // 阅读的章节位置
	CreatedAt        *gtime.Time //
	UpdatedAt        *gtime.Time //
	DeletedAt        *gtime.Time //
}
