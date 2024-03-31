// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// BookTagRelation is the golang structure for table book_tag_relation.
type BookTagRelation struct {
	Id     uint `json:"id"      ` //
	TagId  uint `json:"tag_id"  ` // book_tag.id
	BookId uint `json:"book_id" ` // book.id
}
