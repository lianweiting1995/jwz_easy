package global

import (
	"jwz_easy/app/api/internal/composer/event"
	"jwz_easy/app/api/internal/composer/gofund"
)

var (
	ComposerGoFund *gofund.GoFund
	ImgDomain      string
	Event          *event.Event
)
