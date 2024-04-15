package collect

// collectCateBooksResp 采集结果结构体
type collectCateBooksResp struct {
	Msg  string         `json:"msg"`
	Code int            `json:"code"`
	Data []cateBookData `json:"data"`
}

type cateBookData struct {
	BookId       int     `json:"book_id"`
	BookFinish   int     `json:"book_finish"` // 是否完结
	BookPic      string  `json:"book_pic"`
	BookName     string  `json:"book_name"`
	BookScoreNum int     `json:"book_scoreNum"`
	BookAuthor   string  `json:"book_author"`
	BookScore    float64 `json:"book_score"`
	BookSize     int     `json:"book_size"`
	BookAddTime  string  `json:"book_addtime"`
	CategoryName string  `json:"categoryName"`
	BookDesc     string  `json:"book_desc"`
	BookSizes    float64 `json:"book_sizes"`
}
