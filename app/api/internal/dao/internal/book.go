// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// BookDao is the data access object for table book.
type BookDao struct {
	table   string      // table is the underlying table name of the DAO.
	group   string      // group is the database configuration group name of current DAO.
	columns BookColumns // columns contains all the column names of Table for convenient usage.
}

// BookColumns defines and stores column names for table book.
type BookColumns struct {
	Id                   string //
	AuthorId             string // author.id
	CollectBookId        string // 采集目标在源站ID
	LastBookSourceId     string // 最后使用的资源id:book_source.id
	Title                string // 标题
	UserCollectNumber    string // 收藏数
	Description          string // 简介
	Cover                string // 封面
	CoverPath            string // 下载的封面路径
	FontSize             string // 总字数
	IsFinish             string // 是否完结：1=完结,2=连载中,3=已断更
	IsDownload           string // 下载状态：1=等待下载,2=下载完成
	IsRecommend          string // 是否推荐：0=待推荐，1=推荐
	IsShow               string // 是否展示：0=关闭展示,1=展示
	DownloadChapters     string // 下载的章节数据：[{index: 索引值, title: 标题, path: 下载相对路径}]
	DownloadBookSourceId string // 下载的源ID
	AddAt                string // 加入时间
	LastUpdateAt         string // 书籍的最近更新时间
	ChapterNumber        string // 章节数
	LastChapterName      string // 最后章节
	CreatedAt            string //
	UpdatedAt            string //
	DeletedAt            string //
}

// bookColumns holds the columns for table book.
var bookColumns = BookColumns{
	Id:                   "id",
	AuthorId:             "author_id",
	CollectBookId:        "collect_book_id",
	LastBookSourceId:     "last_book_source_id",
	Title:                "title",
	UserCollectNumber:    "user_collect_number",
	Description:          "description",
	Cover:                "cover",
	CoverPath:            "cover_path",
	FontSize:             "font_size",
	IsFinish:             "is_finish",
	IsDownload:           "is_download",
	IsRecommend:          "is_recommend",
	IsShow:               "is_show",
	DownloadChapters:     "download_chapters",
	DownloadBookSourceId: "download_book_source_id",
	AddAt:                "add_at",
	LastUpdateAt:         "last_update_at",
	ChapterNumber:        "chapter_number",
	LastChapterName:      "last_chapter_name",
	CreatedAt:            "created_at",
	UpdatedAt:            "updated_at",
	DeletedAt:            "deleted_at",
}

// NewBookDao creates and returns a new DAO object for table data access.
func NewBookDao() *BookDao {
	return &BookDao{
		group:   "default",
		table:   "book",
		columns: bookColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *BookDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of current dao.
func (dao *BookDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *BookDao) Columns() BookColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *BookDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *BookDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *BookDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
