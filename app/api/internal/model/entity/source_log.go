// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// SourceLog is the golang structure for table source_log.
type SourceLog struct {
	Id            uint   `json:"id"             ` //
	BookId        uint   `json:"book_id"        ` // book_id
	SourceId      uint   `json:"source_id"      ` // book_source.id
	CollectNumber uint   `json:"collect_number" ` // 采集数量
	Date          string `json:"date"           ` // 日期
}
