// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// CollectWebAnalysisDao is the data access object for table collect_web_analysis.
type CollectWebAnalysisDao struct {
	table   string                    // table is the underlying table name of the DAO.
	group   string                    // group is the database configuration group name of current DAO.
	columns CollectWebAnalysisColumns // columns contains all the column names of Table for convenient usage.
}

// CollectWebAnalysisColumns defines and stores column names for table collect_web_analysis.
type CollectWebAnalysisColumns struct {
	Id           string //
	CollectWebId string // collect_web.id
	Date         string // 日期
	Count        string // 次数
	FailedCount  string // 失败次数
}

// collectWebAnalysisColumns holds the columns for table collect_web_analysis.
var collectWebAnalysisColumns = CollectWebAnalysisColumns{
	Id:           "id",
	CollectWebId: "collect_web_id",
	Date:         "date",
	Count:        "count",
	FailedCount:  "failed_count",
}

// NewCollectWebAnalysisDao creates and returns a new DAO object for table data access.
func NewCollectWebAnalysisDao() *CollectWebAnalysisDao {
	return &CollectWebAnalysisDao{
		group:   "default",
		table:   "collect_web_analysis",
		columns: collectWebAnalysisColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *CollectWebAnalysisDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of current dao.
func (dao *CollectWebAnalysisDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *CollectWebAnalysisDao) Columns() CollectWebAnalysisColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *CollectWebAnalysisDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *CollectWebAnalysisDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *CollectWebAnalysisDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
