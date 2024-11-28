// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Book is the golang structure for table book.
type Book struct {
	Id                   uint        `json:"id"                      orm:"id"                      ` //
	AuthorId             uint        `json:"author_id"               orm:"author_id"               ` // author.id
	CollectBookId        int         `json:"collect_book_id"         orm:"collect_book_id"         ` // 采集目标在源站ID
	LastBookSourceId     uint64      `json:"last_book_source_id"     orm:"last_book_source_id"     ` // 最后使用的资源id:book_source.id
	Title                string      `json:"title"                   orm:"title"                   ` // 标题
	UserCollectNumber    int         `json:"user_collect_number"     orm:"user_collect_number"     ` // 收藏数
	Description          string      `json:"description"             orm:"description"             ` // 简介
	Cover                string      `json:"cover"                   orm:"cover"                   ` // 封面
	CoverPath            string      `json:"cover_path"              orm:"cover_path"              ` // 下载的封面路径
	FontSize             int         `json:"font_size"               orm:"font_size"               ` // 总字数
	IsFinish             int         `json:"is_finish"               orm:"is_finish"               ` // 是否完结：1=完结,2=连载中,3=已断更
	IsDownload           uint        `json:"is_download"             orm:"is_download"             ` // 下载状态：1=等待下载,2=下载完成
	IsRecommend          int         `json:"is_recommend"            orm:"is_recommend"            ` // 是否推荐：0=待推荐，1=推荐
	IsShow               int         `json:"is_show"                 orm:"is_show"                 ` // 是否展示：0=关闭展示,1=展示
	DownloadChapters     string      `json:"download_chapters"       orm:"download_chapters"       ` // 下载的章节数据：[{index: 索引值, title: 标题, path: 下载相对路径}]
	DownloadBookSourceId int         `json:"download_book_source_id" orm:"download_book_source_id" ` // 下载的源ID
	AddAt                *gtime.Time `json:"add_at"                  orm:"add_at"                  ` // 加入时间
	LastUpdateAt         *gtime.Time `json:"last_update_at"          orm:"last_update_at"          ` // 书籍的最近更新时间
	ChapterNumber        int         `json:"chapter_number"          orm:"chapter_number"          ` // 章节数
	LastChapterName      string      `json:"last_chapter_name"       orm:"last_chapter_name"       ` // 最后章节
	CreatedAt            *gtime.Time `json:"created_at"              orm:"created_at"              ` //
	UpdatedAt            *gtime.Time `json:"updated_at"              orm:"updated_at"              ` //
	DeletedAt            *gtime.Time `json:"deleted_at"              orm:"deleted_at"              ` //
}
