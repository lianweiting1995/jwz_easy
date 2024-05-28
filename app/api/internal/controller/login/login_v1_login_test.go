package login_test

import (
	"context"
	"fmt"
	"jwz_easy/app/api/internal/controller/login"
	"sync"
	"testing"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"

	v12 "jwz_easy/app/api/api/login/v1"
	ctx2 "jwz_easy/app/api/internal/const/ctx"
	_ "jwz_easy/app/api/internal/logic"
)

func TestControllerV1_Login(t *testing.T) {
	v1 := &login.ControllerV1{}
	ctx := context.Background()
	ctx = context.WithValue(ctx, ctx2.ClientIp, "10.0.1.242")

	wg := sync.WaitGroup{}

	for i := 1; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := v1.Login(ctx, &v12.LoginReq{
				Account:  "1339861751@qq.com",
				Password: "123456",
			})
			if err != nil {
				fmt.Printf("%+v", err)
			}
		}()
	}

	wg.Wait()

}
