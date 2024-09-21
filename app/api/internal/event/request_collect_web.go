package event

const RequestCollectWebEvent EventType = "request_collect_web"

type RequestCollectWebPayload struct {
	Url           string
	Code          int
	FailedMessage string
}
