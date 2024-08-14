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
