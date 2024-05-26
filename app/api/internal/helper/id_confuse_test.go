package helper_test

import (
	"fmt"
	"testing"

	"jwz_easy/app/api/internal/helper"
)

func TestIDConfuse_Encode(t *testing.T) {
	var id int64 = 2
	obj := helper.NewIDConfuse()
	result, err := obj.Encode(id, []byte("li"))
	if err != nil {
		panic(err)
	}
	fmt.Println(result)
}

func TestIDConfuse_Decode(t *testing.T) {
	id := "MmxpAg=="
	obj := helper.NewIDConfuse()
	result, err := obj.Decode(id, []byte("li"))
	if err != nil {
		panic(err)
	}
	fmt.Println(result)
}
