package model

import "time"

type BookInput struct {
	AuthorId      uint
	Title         string
	Description   string
	Cover         string
	CollectBookId int
}

type BookListInput struct {
	CategoryId int
	Keyword    string
	TagId      int
	PageSize   int
	LastId     int
	Page       int
}

type BookListOutput struct {
	Count int
	Books []Book
}

type Book struct {
	Id          uint
	Author      string
	Title       string
	Cover       string
	Description string
	LastUpdate  time.Time
	Tags        []BookTag
	Sources     []Source
	Cates       []BookCate
}

type BookCate struct {
	ID   uint
	Name string
}

type BookTag struct {
	Id   uint
	Name string
}

type Source struct {
	Id              uint
	Url             string
	ChapterNumber   int
	LastUpdate      time.Time
	WebName         string
	Rule            string
	CustomRule      string
	LastChapterName string
}

type BookDelInput struct {
	Id int
}

type BookDetailInput struct {
	ID int
}

type BookChapterSourceIntput struct {
	BookSourceId int
}

type BookChapterSourceOutput struct {
	CustomRule  string
	Rule        string
	Url         string
	Domain      string
	BookId      uint
	Content     []byte
	IsProxy     bool
	IsFinsh     bool
	LastCollect time.Time // 内容的最后更新时间
}
