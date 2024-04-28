// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// UserMap is the golang structure of table user_map for DAO operations like Where/Data.
type UserMap struct {
	g.Meta `orm:"table:user_map, do:true"`
	Ip     interface{} // 用户IP
	Uid    interface{} // 用户ID，匿名用户为0
	Date   interface{} // 统计日期
}
