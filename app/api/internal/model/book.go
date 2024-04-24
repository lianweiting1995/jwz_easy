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
	Url           string
	ChapterNumber int
	LastUpdate    time.Time
	WebName       string
	Rule          SourceRule
}

type SourceRule struct {
	Encoded    string `json:"encoded"`
	ChapterUrl struct {
		Rule    string `json:"rule"`
		Replace string `json:"replace"`
	} `json:"chapter_url"`
	ChapterVip struct {
		Rule string `json:"rule"`
	} `json:"chapter_vip"`
	ChapterName struct {
		Rule    string `json:"rule"`
		Replace string `json:"replace"`
	} `json:"chapter_name"`
	ChapterPage struct {
		Rule    string `json:"rule"`
		Replace string `json:"replace"`
	} `json:"chapter_page"`
	ChapterText struct {
		Rule    string `json:"rule"`
		Replace string `json:"replace"`
	} `json:"chapter_text"`
	ChapterPageBeat struct {
		Rule    string `json:"rule"`
		Replace string `json:"replace"`
	} `json:"chapter_page_beat"`
}

type BookDelInput struct {
	Id int
}

type BookDetailInput struct {
	ID int
}
