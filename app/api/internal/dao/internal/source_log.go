// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// SourceLogDao is the data access object for table source_log.
type SourceLogDao struct {
	table   string           // table is the underlying table name of the DAO.
	group   string           // group is the database configuration group name of current DAO.
	columns SourceLogColumns // columns contains all the column names of Table for convenient usage.
}

// SourceLogColumns defines and stores column names for table source_log.
type SourceLogColumns struct {
	Id            string //
	BookId        string // book_id
	SourceId      string // book_source.id
	CollectNumber string // 采集数量
	Date          string // 日期
}

// sourceLogColumns holds the columns for table source_log.
var sourceLogColumns = SourceLogColumns{
	Id:            "id",
	BookId:        "book_id",
	SourceId:      "source_id",
	CollectNumber: "collect_number",
	Date:          "date",
}

// NewSourceLogDao creates and returns a new DAO object for table data access.
func NewSourceLogDao() *SourceLogDao {
	return &SourceLogDao{
		group:   "default",
		table:   "source_log",
		columns: sourceLogColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *SourceLogDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of current dao.
func (dao *SourceLogDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *SourceLogDao) Columns() SourceLogColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *SourceLogDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *SourceLogDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *SourceLogDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
