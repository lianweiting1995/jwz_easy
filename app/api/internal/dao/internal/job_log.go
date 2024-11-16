// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// JobLogDao is the data access object for table job_log.
type JobLogDao struct {
	table   string        // table is the underlying table name of the DAO.
	group   string        // group is the database configuration group name of current DAO.
	columns JobLogColumns // columns contains all the column names of Table for convenient usage.
}

// JobLogColumns defines and stores column names for table job_log.
type JobLogColumns struct {
	Id        string // ID
	Name      string // 任务名称
	Type      string // 任务类型：1=站点书采集,2=书籍采集,3=封面采集,4=书籍更新
	Params    string // 参数
	Status    string // 执行状态：1=执行中,2=执行失败,3=执行成功
	Failed    string // 失败原因
	CreatedAt string //
	UpdatedAt string //
}

// jobLogColumns holds the columns for table job_log.
var jobLogColumns = JobLogColumns{
	Id:        "id",
	Name:      "name",
	Type:      "type",
	Params:    "params",
	Status:    "status",
	Failed:    "failed",
	CreatedAt: "created_at",
	UpdatedAt: "updated_at",
}

// NewJobLogDao creates and returns a new DAO object for table data access.
func NewJobLogDao() *JobLogDao {
	return &JobLogDao{
		group:   "default",
		table:   "job_log",
		columns: jobLogColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *JobLogDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of current dao.
func (dao *JobLogDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *JobLogDao) Columns() JobLogColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *JobLogDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *JobLogDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *JobLogDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
