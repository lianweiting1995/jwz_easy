package storage

import (
	"bufio"
	"context"
	"errors"
	"github.com/gogf/gf/v2/errors/gerror"
	"io"
	"os"
	"path/filepath"
)

type Local struct {
}

// Save 保存数据
func (l Local) Save(ctx context.Context, reader io.Reader, path string) error {
	err := checkPath(path)
	if err != nil {
		return err
	}

	fp, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() {
		_ = fp.Close()
	}()

	var size = 1024

	read := bufio.NewReaderSize(reader, size)
	write := bufio.NewWriterSize(fp, size)

	var chunkSize = size
	chunk := make([]byte, chunkSize)

	for {
		n, err := read.Read(chunk)
		if err != nil && !errors.Is(err, io.EOF) {
			return err
		}

		// 读取完毕
		if n == 0 {
			break
		}

		// 写入目标
		if _, err := write.Write(chunk[:n]); err != nil {
			return err
		}

		if err == nil {
			err = write.Flush()
		}
		if err != nil {
			return gerror.Cause(err)
		}
	}

	return gerror.Cause(write.Flush())
}

func checkPath(path string) error {
	filePath := filepath.Dir(path)
	_, err := os.Stat(filePath)

	if err != nil {
		if os.IsNotExist(err) {
			err = os.MkdirAll(filePath, 0755)
			if err != nil {
				return err
			}
		}
	}

	return err
}

func NewILocal() IStorage {
	return Local{}
}
