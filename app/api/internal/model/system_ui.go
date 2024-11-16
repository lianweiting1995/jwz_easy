package model

type GetConfigInput struct {
	Limit int
}

type GetConfigOutput struct {
	IndexIcons []IndexIcon
	Scripts    []Script
	Links      []Link
}

type IndexIcon struct {
	Title string `json:"title"`
	Icon  string `json:"icon"`
	Url   string `json:"url"`
}

type Script struct {
	Url      string `json:"url"`
	Type     string `json:"type"`     // script 类型
	Location string `json:"location"` // 放置的页面位置
}

type Link struct {
	Name string `json:"name"`
	Link string `json:"link"`
}
