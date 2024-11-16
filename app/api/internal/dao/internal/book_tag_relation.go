// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// BookTagRelationDao is the data access object for table book_tag_relation.
type BookTagRelationDao struct {
	table   string                 // table is the underlying table name of the DAO.
	group   string                 // group is the database configuration group name of current DAO.
	columns BookTagRelationColumns // columns contains all the column names of Table for convenient usage.
}

// BookTagRelationColumns defines and stores column names for table book_tag_relation.
type BookTagRelationColumns struct {
	Id     string //
	TagId  string // book_tag.id
	BookId string // book.id
}

// bookTagRelationColumns holds the columns for table book_tag_relation.
var bookTagRelationColumns = BookTagRelationColumns{
	Id:     "id",
	TagId:  "tag_id",
	BookId: "book_id",
}

// NewBookTagRelationDao creates and returns a new DAO object for table data access.
func NewBookTagRelationDao() *BookTagRelationDao {
	return &BookTagRelationDao{
		group:   "default",
		table:   "book_tag_relation",
		columns: bookTagRelationColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *BookTagRelationDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of current dao.
func (dao *BookTagRelationDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *BookTagRelationDao) Columns() BookTagRelationColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *BookTagRelationDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *BookTagRelationDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *BookTagRelationDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
