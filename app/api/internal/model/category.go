package model

type CategoryListInput struct {
	Pid uint
}

type CategoryListOutput struct {
	ID       uint
	Name     string
	Icon     string
	Number   uint
	Children []Category
}

type Category struct {
	ID     uint
	Name   string
	Number uint
	Icon   string
}

type CategoryCreateInput struct {
	Name string
}

type CategoryCreateOutput struct {
	ID   uint
	Name string
}

type GetCateInput struct {
	Sex int
}

type CacheCategoryTagsInput struct {
	Sex int
}

type GetCategoryTagsInput struct {
	CategoryId uint
}

type GetCategoryTagsWithCacheInput struct {
	Sex        int
	CategoryId uint
}

type GetCategoryTagsWithCacheOutput struct {
	Tags      []CategoryTag
	BookCount int
	TagCount  int
}

type CategoryTag struct {
	Id        uint
	Name      string
	BookCount int
}
