package email_test

import (
	"context"
	"testing"

	"jwz_easy/app/api/internal/composer/email"
)

func TestEmail_Send(t *testing.T) {
	e := email.New()
	err := e.Send(context.TODO(), email.EmailPayload{
		To:      "1339861751@qq.com",
		Subject: "Hello",
		Data:    []byte("This is a text ,please send"),
	})
	if err != nil {
		panic(err)
	}
}
