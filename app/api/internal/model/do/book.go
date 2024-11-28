// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// Book is the golang structure of table book for DAO operations like Where/Data.
type Book struct {
	g.Meta               `orm:"table:book, do:true"`
	Id                   interface{} //
	AuthorId             interface{} // author.id
	CollectBookId        interface{} // 采集目标在源站ID
	LastBookSourceId     interface{} // 最后使用的资源id:book_source.id
	Title                interface{} // 标题
	UserCollectNumber    interface{} // 收藏数
	Description          interface{} // 简介
	Cover                interface{} // 封面
	CoverPath            interface{} // 下载的封面路径
	FontSize             interface{} // 总字数
	IsFinish             interface{} // 是否完结：1=完结,2=连载中,3=已断更
	IsDownload           interface{} // 下载状态：1=等待下载,2=下载完成
	IsRecommend          interface{} // 是否推荐：0=待推荐，1=推荐
	IsShow               interface{} // 是否展示：0=关闭展示,1=展示
	DownloadChapters     interface{} // 下载的章节数据：[{index: 索引值, title: 标题, path: 下载相对路径}]
	DownloadBookSourceId interface{} // 下载的源ID
	AddAt                *gtime.Time // 加入时间
	LastUpdateAt         *gtime.Time // 书籍的最近更新时间
	ChapterNumber        interface{} // 章节数
	LastChapterName      interface{} // 最后章节
	CreatedAt            *gtime.Time //
	UpdatedAt            *gtime.Time //
	DeletedAt            *gtime.Time //
}
