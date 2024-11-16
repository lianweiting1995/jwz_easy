package model

type AdInput struct {
	Type  int // 广告类型
	Limit int // 数量
}

type AdOutput struct {
	Items []Ad
}

type Ad struct {
	Title  string
	Desc   string
	Img    string
	Url    string
	Target int
}
