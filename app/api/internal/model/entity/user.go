// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// User is the golang structure for table user.
type User struct {
	Id            uint        `json:"id"              orm:"id"              ` //
	Uuid          string      `json:"uuid"            orm:"uuid"            ` // 唯一ID
	Source        uint        `json:"source"          orm:"source"          ` // 来源
	Avatar        string      `json:"avatar"          orm:"avatar"          ` // 头像
	Nickname      string      `json:"nickname"        orm:"nickname"        ` // 昵称
	Account       string      `json:"account"         orm:"account"         ` // 账号
	Password      string      `json:"password"        orm:"password"        ` //
	Email         string      `json:"email"           orm:"email"           ` // Email
	Type          uint        `json:"type"            orm:"type"            ` // 用户类型：1=游客，2=注册用户
	LastLoginIp   string      `json:"last_login_ip"   orm:"last_login_ip"   ` //
	LastLoginDate *gtime.Time `json:"last_login_date" orm:"last_login_date" ` // 上次登录IP
	CreatedAt     *gtime.Time `json:"created_at"      orm:"created_at"      ` //
	UpdatedAt     *gtime.Time `json:"updated_at"      orm:"updated_at"      ` //
	DeletedAt     *gtime.Time `json:"deleted_at"      orm:"deleted_at"      ` //
}
