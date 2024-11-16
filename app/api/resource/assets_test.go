package resource

import (
	"errors"
	"fmt"
	"io/fs"
	"testing"
)

func TestReadTemplate(t *testing.T) {
	err := fs.WalkDir(Templates, ".", func(path string, d fs.DirEntry, err error) error {
		if d.IsDir() {
			return nil
		} else {
			if err != nil {
				return err
			}
			r, err := fs.ReadFile(Templates, path)
			if err != nil {
				return err
			}
			fmt.Println(string(r))

			return fs.ErrExist
		}
	})
	if err != nil && !errors.Is(err, fs.ErrExist) {
		panic(err)
	}
}
