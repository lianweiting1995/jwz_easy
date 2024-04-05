package helper_test

import (
	"errors"
	"fmt"
	"io"
	"jwz_easy/app/api/internal/helper"
	"net"
	"testing"
)

func TestRequest(t *testing.T) {
	req := helper.NewRequest()
	//req.SetTimeout(2 * time.Second)
	result, code, err := req.Get("https://www.google.com")
	fmt.Println(code)
	if err != nil {
		var netErr net.Error
		if errors.As(err, &netErr); netErr.Timeout() {
			fmt.Println("time out")
		} else {
			panic(err)
		}
		return
	}
	data, err := io.ReadAll(result)
	if err != nil {
		panic(err)
	}
	fmt.Println(string(data))
}
