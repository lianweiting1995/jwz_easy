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
	Url             string
	ChapterNumber   int
	LastUpdate      time.Time
	WebName         string
	Rule            []byte
	LastChapterName string
}

type BookDelInput struct {
	Id int
}

type BookDetailInput struct {
	ID int
}
