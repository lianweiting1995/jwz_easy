package helper_test

import (
	"fmt"
	"testing"
	"time"

	"jwz_easy/app/api/internal/helper"
)

func TestKeyLock_Lock(t *testing.T) {
	k := helper.NewKeyLock()

	key := "demo"
	for i := 0; i < 40; i++ {
		go func(num int) {
			k.LockHandle(key, func() {
				fmt.Println(num)
			})
		}(i)
	}

	time.Sleep(20 * time.Second)
}
