package helper_test

import (
	"fmt"
	"testing"

	"jwz_easy/app/api/internal/helper"
)

func TestIDConfuse_Encode(t *testing.T) {
	var id int64 = 126056
	obj := helper.NewIDConfuse([]byte("*A#@"))
	result, err := obj.Encode(id)
	if err != nil {
		panic(err)
	}
	fmt.Println(result)
}

func TestIDConfuse_Decode(t *testing.T) {
	id := "MTAzMDIzbGlv"
	obj := helper.NewIDConfuse([]byte("li"))
	result, err := obj.Decode(id)
	if err != nil {
		panic(err)
	}
	fmt.Println(result)
}
