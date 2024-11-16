// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// CollectBookAnalysisDao is the data access object for table collect_book_analysis.
type CollectBookAnalysisDao struct {
	table   string                     // table is the underlying table name of the DAO.
	group   string                     // group is the database configuration group name of current DAO.
	columns CollectBookAnalysisColumns // columns contains all the column names of Table for convenient usage.
}

// CollectBookAnalysisColumns defines and stores column names for table collect_book_analysis.
type CollectBookAnalysisColumns struct {
	Id           string //
	CollectWebId string // collect_web.id
	Date         string // 日期
	Count        string // 采集的书籍数
}

// collectBookAnalysisColumns holds the columns for table collect_book_analysis.
var collectBookAnalysisColumns = CollectBookAnalysisColumns{
	Id:           "id",
	CollectWebId: "collect_web_id",
	Date:         "date",
	Count:        "count",
}

// NewCollectBookAnalysisDao creates and returns a new DAO object for table data access.
func NewCollectBookAnalysisDao() *CollectBookAnalysisDao {
	return &CollectBookAnalysisDao{
		group:   "default",
		table:   "collect_book_analysis",
		columns: collectBookAnalysisColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *CollectBookAnalysisDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of current dao.
func (dao *CollectBookAnalysisDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *CollectBookAnalysisDao) Columns() CollectBookAnalysisColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *CollectBookAnalysisDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *CollectBookAnalysisDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *CollectBookAnalysisDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
