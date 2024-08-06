// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// SystemUi is the golang structure of table system_ui for DAO operations like Where/Data.
type SystemUi struct {
	g.Meta  `orm:"table:system_ui, do:true"`
	Id      interface{} // ID
	Title   interface{} // 标题
	Weight  interface{} // 权重
	Type    interface{} // 类型：1=首页icon;2=广告script链接;3=友链
	Disable interface{} // 开关：1=启用,2=关闭
	Config  interface{} // 配置项
}
