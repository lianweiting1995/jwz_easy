// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// AdAnalysisDao is the data access object for table ad_analysis.
type AdAnalysisDao struct {
	table   string            // table is the underlying table name of the DAO.
	group   string            // group is the database configuration group name of current DAO.
	columns AdAnalysisColumns // columns contains all the column names of Table for convenient usage.
}

// AdAnalysisColumns defines and stores column names for table ad_analysis.
type AdAnalysisColumns struct {
	Id        string //
	AdId      string // ad.id
	Ip        string // 浏览IP
	Country   string // 国家
	Pv        string // 点击率
	Date      string // 日期
	Hour      string // 时
	CreatedAt string //
	UpdatedAt string //
	DeletedAt string //
}

// adAnalysisColumns holds the columns for table ad_analysis.
var adAnalysisColumns = AdAnalysisColumns{
	Id:        "id",
	AdId:      "ad_id",
	Ip:        "ip",
	Country:   "country",
	Pv:        "pv",
	Date:      "date",
	Hour:      "hour",
	CreatedAt: "created_at",
	UpdatedAt: "updated_at",
	DeletedAt: "deleted_at",
}

// NewAdAnalysisDao creates and returns a new DAO object for table data access.
func NewAdAnalysisDao() *AdAnalysisDao {
	return &AdAnalysisDao{
		group:   "default",
		table:   "ad_analysis",
		columns: adAnalysisColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *AdAnalysisDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of current dao.
func (dao *AdAnalysisDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *AdAnalysisDao) Columns() AdAnalysisColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *AdAnalysisDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *AdAnalysisDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *AdAnalysisDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
