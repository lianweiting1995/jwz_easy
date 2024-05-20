// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// BookTag is the golang structure for table book_tag.
type BookTag struct {
	Id        uint        `json:"id"         orm:"id"         ` //
	Name      string      `json:"name"       orm:"name"       ` //
	CreatedAt *gtime.Time `json:"created_at" orm:"created_at" ` //
	UpdatedAt *gtime.Time `json:"updated_at" orm:"updated_at" ` //
	DeletedAt *gtime.Time `json:"deleted_at" orm:"deleted_at" ` //
}
