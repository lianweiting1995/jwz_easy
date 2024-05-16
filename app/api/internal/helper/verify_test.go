package helper

import (
	"context"
	"testing"

	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
)

func TestVerify_Check(t *testing.T) {
	v := NewVerify()
	code := "t2zKig"
	err := v.Check(context.TODO(), "13387", code)
	if err != nil {
		panic(err)
	}
}

func TestVerify_Put(t *testing.T) {
	v := NewVerify()
	code := v.GenerateCode(6)
	err := v.Put(context.TODO(), "13387", code)
	if err != nil {
		panic(err)
	}
}
