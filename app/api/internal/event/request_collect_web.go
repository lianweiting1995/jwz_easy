package event

const RequestCollectWebEvent EventType = "request_collect_web"

type RequestCollectWebPay struct {
	Url           string
	Code          int
	FailedMessage string
}
