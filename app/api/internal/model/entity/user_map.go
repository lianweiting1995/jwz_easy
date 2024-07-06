// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// UserMap is the golang structure for table user_map.
type UserMap struct {
	Ip   string `json:"ip"   orm:"ip"   ` // 用户IP
	Uid  uint   `json:"uid"  orm:"uid"  ` // 用户ID，匿名用户为0
	Date string `json:"date" orm:"date" ` // 统计日期
}
