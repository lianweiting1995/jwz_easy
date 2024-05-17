package email_test

import (
	"context"
	"testing"

	"jwz_easy/app/api/internal/composer/email"
)

func TestEmail_Send(t *testing.T) {
	e := email.New()
	err := e.Send(context.TODO(), email.EmailPayload{
		To:          "1339861751@qq.com",
		Subject:     "聚文斋验证码",
		ContentType: "text/html",
		Data: []byte(`
`),
	})
	if err != nil {
		panic(err)
	}
}
