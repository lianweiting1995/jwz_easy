// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// PittedFrom is the golang structure of table pitted_from for DAO operations like Where/Data.
type PittedFrom struct {
	g.Meta `orm:"table:pitted_from, do:true"`
	Id     interface{} // ID
	Info   interface{} // 附属信息
	Source interface{} // 来源：1=百度,2=bing,3=google
}
