// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// BookSourceDao is the data access object for table book_source.
type BookSourceDao struct {
	table   string            // table is the underlying table name of the DAO.
	group   string            // group is the database configuration group name of current DAO.
	columns BookSourceColumns // columns contains all the column names of Table for convenient usage.
}

// BookSourceColumns defines and stores column names for table book_source.
type BookSourceColumns struct {
	Id               string //
	BookId           string // book.id
	CollectWebId     string // book_collect_web.id
	Url              string // 跳转链接
	DescUrl          string // 详情链接
	ChapterNumber    string // 章节数
	LastChapterName  string // 最后的章节名称
	LastUpdateAt     string // 最后的更新时间
	LastCollectAt    string // 最后的采集时间
	Chapters         string // 章节列表
	Content          string // 文本内容
	ChapterLastIndex string // 采集章节的最后索引
	Weight           string // 权重，越大则优先选中
	CreatedAt        string //
	UpdatedAt        string //
	DeletedAt        string //
	LastIndex        string // 最后的章节位置
}

// bookSourceColumns holds the columns for table book_source.
var bookSourceColumns = BookSourceColumns{
	Id:               "id",
	BookId:           "book_id",
	CollectWebId:     "collect_web_id",
	Url:              "url",
	DescUrl:          "desc_url",
	ChapterNumber:    "chapter_number",
	LastChapterName:  "last_chapter_name",
	LastUpdateAt:     "last_update_at",
	LastCollectAt:    "last_collect_at",
	Chapters:         "chapters",
	Content:          "content",
	ChapterLastIndex: "chapter_last_index",
	Weight:           "weight",
	CreatedAt:        "created_at",
	UpdatedAt:        "updated_at",
	DeletedAt:        "deleted_at",
	LastIndex:        "last_index",
}

// NewBookSourceDao creates and returns a new DAO object for table data access.
func NewBookSourceDao() *BookSourceDao {
	return &BookSourceDao{
		group:   "default",
		table:   "book_source",
		columns: bookSourceColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *BookSourceDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of current dao.
func (dao *BookSourceDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *BookSourceDao) Columns() BookSourceColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *BookSourceDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *BookSourceDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *BookSourceDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
