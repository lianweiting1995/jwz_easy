package storage_test

import (
	"context"
	"jwz_easy/app/api/internal/composer/storage"
	"os"
	"testing"
)

func TestLocalStorage_Save(t *testing.T) {
	local := storage.NewILocal()
	ctx := context.TODO()

	//r := bytes.NewReader([]byte("hello world\n"))

	fp, _ := os.Open("/Users/lianweiting/Pictures/R-C.jpeg")
	defer fp.Close()

	err := local.Save(ctx, fp, "/Users/lianweiting/GolandProjects/jwz_easy/file/cover1/demo1.jpeg")
	if err != nil {
		panic(err)
	}
}
