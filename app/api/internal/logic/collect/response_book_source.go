package collect

type BookInfo struct {
	BookID            int    `json:"book_id"`
	BookCID           int    `json:"book_cid"`
	BookName          string `json:"book_name"`
	BookLeading       string `json:"book_leading"`
	BookPic           string `json:"book_pic"`
	BookKeywords      string `json:"book_keywords"`
	BookInitial       string `json:"book_initial"`
	BookAuthor        string `json:"book_author"`
	BookIntro         string `json:"book_intro"`
	BookNotice        string `json:"book_notice"`
	BookLastSourceID  int    `json:"book_lastsourceId"`
	BookLastChapterID int    `json:"book_lastchapterid"`
	BookLastChapter   string `json:"book_lastchapter"`
	BookSize          int    `json:"book_size"`
	BookDayVisit      int    `json:"book_dayvisit"`
	BookWeekVisit     int    `json:"book_weekvisit"`
	BookMonthVisit    int    `json:"book_monthvisit"`
	BookAllVisit      int    `json:"book_allvisit"`
	BookScoreNum      int    `json:"book_scoreNum"`
	BookScore         int    `json:"book_score"`
	BookGoodNum       int    `json:"book_goodnum"`
	BookBadNum        int    `json:"book_badnum"`
	BookSearchNum     int    `json:"book_search_num"`
	BookMonthComment  int    `json:"book_monthcomment"`
	BookMonthSheet    int    `json:"book_monthsheet"`
	BookFinish        int    `json:"book_finish"`
	BookStatus        int    `json:"book_status"`
	BookRecd          int    `json:"book_recd"`
	BookLock          int    `json:"book_lock"`
	BookResource      int    `json:"book_resource"`
	BookVisitLock     int    `json:"book_visit_lock"`
	BookEditMark      int    `json:"book_edit_mark"`
	BookUptime        int64  `json:"book_uptime"`
	BookAddTime       int64  `json:"book_addtime"`
	InSheet           bool   `json:"in_sheet"`
}

type BookResource struct {
	SourceLastChapter       string `json:"sourceLastChapter"`
	SourceChapterNum        int    `json:"sourceChapterNum"`
	SourceLastChapterUpdate string `json:"sourceLastChapterUpdate"`
	SourceDesc              string `json:"sourceDesc"`
	SourceName              string `json:"sourceName"`
	ChapterPage             struct {
		Rule    string `json:"rule"`
		Replace string `json:"replace"`
	} `json:"chapterPage"`
	ChapterPageBeat struct {
		Rule    string `json:"rule"`
		Replace string `json:"replace"`
	} `json:"chapterPageBeat"`
	ChapterUrl struct {
		Rule    string `json:"rule"`
		Replace string `json:"replace"`
	} `json:"chapterUrl"`
	ChapterName struct {
		Rule    string `json:"rule"`
		Replace string `json:"replace"`
	} `json:"chapterName"`
	ChapterText struct {
		Rule    string `json:"rule"`
		Replace string `json:"replace"`
	} `json:"chapterText"`
	ChapterVip struct {
		Rule string `json:"rule"`
	} `json:"chapterVip"`
	Encoded        string `json:"encoded"`
	ChapterPageUrl string `json:"chapterPageUrl"`
}

type BookData struct {
	Info      BookInfo       `json:"info"`
	Resources []BookResource `json:"resources"`
}

type BookRespTmp struct {
	Msg  string `json:"msg"`
	Code int    `json:"code"`
}

type BookResp struct {
	Msg  string   `json:"msg"`
	Code int      `json:"code"`
	Data BookData `json:"data"`
}
