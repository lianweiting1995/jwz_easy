package email

import (
	"context"
	"crypto/tls"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"gopkg.in/gomail.v2"
)

type Email struct {
}

type EmailPayload struct {
	To          string
	Subject     string
	Data        []byte
	ContentType string
}

type cfg struct {
	From string
	Pass string
	Port int
	Host string
	Ssl  bool
}

func New() Email {
	return Email{}
}

func (e Email) Send(ctx context.Context, payload EmailPayload) error {
	emailVar, err := g.Cfg().Get(ctx, "email")
	if err != nil {
		return gerror.Cause(err)
	}
	var c cfg
	err = emailVar.Scan(&c)
	if err != nil {
		return gerror.Cause(err)
	}
	if payload.ContentType == "" {
		payload.ContentType = "text/plain"
	}
	m := gomail.NewMessage()
	m.SetHeader("From", c.From)
	m.SetHeader("To", payload.To)
	m.SetHeader("Subject", payload.Subject)
	m.SetBody(payload.ContentType, string(payload.Data))
	d := gomail.NewDialer(c.Host, c.Port, c.From, c.Pass)
	d.TLSConfig = &tls.Config{InsecureSkipVerify: c.Ssl}

	err = d.DialAndSend(m)

	return gerror.Cause(err)
}
