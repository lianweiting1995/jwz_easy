// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// User is the golang structure of table user for DAO operations like Where/Data.
type User struct {
	g.Meta        `orm:"table:user, do:true"`
	Id            interface{} //
	Uuid          interface{} // 唯一ID
	Source        interface{} // 来源
	Avatar        interface{} // 头像
	Nickname      interface{} // 昵称
	Account       interface{} // 账号
	Password      interface{} //
	Email         interface{} // Email
	Type          interface{} // 用户类型：1=游客，2=注册用户
	LastLoginIp   interface{} //
	LastLoginDate *gtime.Time // 上次登录IP
	CreatedAt     *gtime.Time //
	UpdatedAt     *gtime.Time //
	DeletedAt     *gtime.Time //
}
