package helper_test

import (
	"fmt"
	"jwz_easy/app/api/internal/helper"
	"testing"
	"time"
)

func TestKeyLock_Lock(t *testing.T) {
	k := helper.NewKeyLock()
	key := "demo"
	for i := 0; i < 2; i++ {
		j := i
		go func() {
			k.Lock(key, func() {
				fmt.Println(j)
				time.Sleep(5 * time.Second)
			})
		}()
	}

	time.Sleep(20 * time.Second)
}
