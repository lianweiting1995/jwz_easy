// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// RequestLog is the golang structure of table request_log for DAO operations like Where/Data.
type RequestLog struct {
	g.Meta `orm:"table:request_log, do:true"`
	Id     interface{} //
	Ip     interface{} // IP
	Uid    interface{} // 用户ID
	Host   interface{} // 来源域名
	Year   interface{} // 年
	Month  interface{} // 月
	Day    interface{} // 日
	Number interface{} // 请求次数
}
