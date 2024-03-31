package model

type CategoryListInput struct {
}

type CategoryListOutput struct {
	ID       uint
	Name     string
	Children []Category
}

type Category struct {
	ID   uint
	Name string
}

type CategoryCreateInput struct {
	Name string
}

type CategoryCreateOutput struct {
	ID   uint
	Name string
}
