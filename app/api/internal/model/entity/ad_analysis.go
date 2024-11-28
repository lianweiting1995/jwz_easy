// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// AdAnalysis is the golang structure for table ad_analysis.
type AdAnalysis struct {
	Id        uint        `json:"id"         orm:"id"         ` //
	AdId      uint        `json:"ad_id"      orm:"ad_id"      ` // ad.id
	Ip        string      `json:"ip"         orm:"ip"         ` // 浏览IP
	Country   string      `json:"country"    orm:"country"    ` // 国家
	Pv        uint        `json:"pv"         orm:"pv"         ` // 点击率
	Date      string      `json:"date"       orm:"date"       ` // 日期
	Hour      string      `json:"hour"       orm:"hour"       ` // 时
	CreatedAt *gtime.Time `json:"created_at" orm:"created_at" ` //
	UpdatedAt *gtime.Time `json:"updated_at" orm:"updated_at" ` //
	DeletedAt *gtime.Time `json:"deleted_at" orm:"deleted_at" ` //
}
