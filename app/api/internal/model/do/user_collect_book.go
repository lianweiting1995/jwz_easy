// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// UserCollectBook is the golang structure of table user_collect_book for DAO operations like Where/Data.
type UserCollectBook struct {
	g.Meta              `orm:"table:user_collect_book, do:true"`
	Id                  interface{} //
	BookId              interface{} // 书籍ID
	Uid                 interface{} // 用户ID
	LastReadIndex       interface{} // 最后阅读的位置
	LastReadChapterName interface{} // 最后阅读的章节名称
	LastReadAt          *gtime.Time // 最后阅读时间
	CreatedAt           *gtime.Time //
	DeletedAt           *gtime.Time //
}
