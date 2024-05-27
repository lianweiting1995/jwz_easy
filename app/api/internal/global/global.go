package global

import (
	"jwz_easy/app/api/internal/composer/event"
	"jwz_easy/app/api/internal/composer/gofund"
	"jwz_easy/app/api/internal/helper"
)

var (
	ComposerGoFund *gofund.GoFund
	ImgDomain      string
	Event          *event.Event
	IdConfuse      helper.IDConfuse
)
