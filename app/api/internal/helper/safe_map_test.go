package helper_test

import (
	"fmt"
	"testing"

	"jwz_easy/app/api/internal/helper"
)

func TestSafeMap_Get(t *testing.T) {
	sm := helper.NewSafeMap()
	sm.Set("demo", "xxxxx")
	result := sm.Get("demo")
	fmt.Println(result)
}
