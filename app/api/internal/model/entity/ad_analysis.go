// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// AdAnalysis is the golang structure for table ad_analysis.
type AdAnalysis struct {
	Id        uint        `json:"id"         ` //
	AdId      uint        `json:"ad_id"      ` // ad.id
	Ip        string      `json:"ip"         ` // 浏览IP
	Country   string      `json:"country"    ` // 国家
	Pv        uint        `json:"pv"         ` // 点击率
	Date      string      `json:"date"       ` // 日期
	Hour      string      `json:"hour"       ` // 时
	CreatedAt *gtime.Time `json:"created_at" ` //
	UpdatedAt *gtime.Time `json:"updated_at" ` //
	DeletedAt *gtime.Time `json:"deleted_at" ` //
}
