// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// PittedFromDao is the data access object for table pitted_from.
type PittedFromDao struct {
	table   string            // table is the underlying table name of the DAO.
	group   string            // group is the database configuration group name of current DAO.
	columns PittedFromColumns // columns contains all the column names of Table for convenient usage.
}

// PittedFromColumns defines and stores column names for table pitted_from.
type PittedFromColumns struct {
	Id     string // ID
	Info   string // 附属信息
	Source string // 来源：1=百度,2=bing,3=google
}

// pittedFromColumns holds the columns for table pitted_from.
var pittedFromColumns = PittedFromColumns{
	Id:     "id",
	Info:   "info",
	Source: "source",
}

// NewPittedFromDao creates and returns a new DAO object for table data access.
func NewPittedFromDao() *PittedFromDao {
	return &PittedFromDao{
		group:   "default",
		table:   "pitted_from",
		columns: pittedFromColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *PittedFromDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of current dao.
func (dao *PittedFromDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *PittedFromDao) Columns() PittedFromColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *PittedFromDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *PittedFromDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *PittedFromDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
