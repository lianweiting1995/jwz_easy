package model

type GetConfigInput struct {
	Limit int
}

type GetConfigOutput struct {
	IndexIcons []IndexIcon
}

type IndexIcon struct {
	Title string
	Icon  string
	Url   string
}
