package word

var ()

func init() {
	err := seg.LoadDict("zh_s", "zh_t")
	if err != nil {
		panic(err)
	}
}

type Word struct {
}

func (w Word) Cut(word string) {
	segNew.Cut()
}
