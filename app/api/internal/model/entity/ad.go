// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Ad is the golang structure for table ad.
type Ad struct {
	Id        uint        `json:"id"         orm:"id"         ` //
	Title     string      `json:"title"      orm:"title"      ` //
	Desc      string      `json:"desc"       orm:"desc"       ` // 详情
	Link      string      `json:"link"       orm:"link"       ` //
	Cover     string      `json:"cover"      orm:"cover"      ` //
	Type      int         `json:"type"       orm:"type"       ` // 类型：1=首页滚动,2=详情,3=内容,4=弹窗
	Rule      string      `json:"rule"       orm:"rule"       ` // 广告规则
	Tags      string      `json:"tags"       orm:"tags"       ` // 广告标签
	ExpireAt  *gtime.Time `json:"expire_at"  orm:"expire_at"  ` // 有效时长
	CreatedAt *gtime.Time `json:"created_at" orm:"created_at" ` //
	UpdatedAt *gtime.Time `json:"updated_at" orm:"updated_at" ` //
	DeletedAt *gtime.Time `json:"deleted_at" orm:"deleted_at" ` //
	Target    int         `json:"target"     orm:"target"     ` // 跳转方式：1=内部跳转,2=外部跳转,3=拉起小窗口
}
