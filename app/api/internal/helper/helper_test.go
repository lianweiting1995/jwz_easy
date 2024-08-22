package helper_test

import (
	"fmt"
	"jwz_easy/app/api/internal/helper"
	"testing"
)

func TestUnique(t *testing.T) {
	data := []int{1, 3, 4, 1, 3}
	data = helper.Unique[int, int](data, func(item int) int {
		return item
	})
	fmt.Println(data)
}
