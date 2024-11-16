// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// AdUserLogDao is the data access object for table ad_user_log.
type AdUserLogDao struct {
	table   string           // table is the underlying table name of the DAO.
	group   string           // group is the database configuration group name of current DAO.
	columns AdUserLogColumns // columns contains all the column names of Table for convenient usage.
}

// AdUserLogColumns defines and stores column names for table ad_user_log.
type AdUserLogColumns struct {
	Id        string //
	AdId      string // ad.id
	Pv        string // 点击量
	Uid       string // 用户ID
	CreatedAt string //
	UpdatedAt string //
	DeletedAt string //
}

// adUserLogColumns holds the columns for table ad_user_log.
var adUserLogColumns = AdUserLogColumns{
	Id:        "id",
	AdId:      "ad_id",
	Pv:        "pv",
	Uid:       "uid",
	CreatedAt: "created_at",
	UpdatedAt: "updated_at",
	DeletedAt: "deleted_at",
}

// NewAdUserLogDao creates and returns a new DAO object for table data access.
func NewAdUserLogDao() *AdUserLogDao {
	return &AdUserLogDao{
		group:   "default",
		table:   "ad_user_log",
		columns: adUserLogColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *AdUserLogDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of current dao.
func (dao *AdUserLogDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *AdUserLogDao) Columns() AdUserLogColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *AdUserLogDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *AdUserLogDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *AdUserLogDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
