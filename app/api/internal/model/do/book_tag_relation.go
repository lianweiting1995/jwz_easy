// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// BookTagRelation is the golang structure of table book_tag_relation for DAO operations like Where/Data.
type BookTagRelation struct {
	g.Meta `orm:"table:book_tag_relation, do:true"`
	Id     interface{} //
	TagId  interface{} // book_tag.id
	BookId interface{} // book.id
}
