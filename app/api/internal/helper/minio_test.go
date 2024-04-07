package helper_test

import (
	"fmt"
	"github.com/gogf/gf/v2/frame/g"
	"io"
	"jwz_easy/app/api/internal/conf"
	"jwz_easy/app/api/internal/helper"
	"os"
	"testing"
)

import (
	"context"
)

func TestMinio_Upload(t *testing.T) {
	miniCnf := conf.Minio{}
	minio, err := helper.NewMinio(miniCnf.Endpoint, miniCnf.AccessKeyId, miniCnf.SecretAccessKey, miniCnf.UseSsl)
	if err != nil {
		panic(err)
	}
	info, err := minio.Upload(context.Background(), miniCnf.Bucket, "/home/lian/Pictures/demo.jpg", "demo.jpg")
	if err != nil {
		panic(err)
	}
	fmt.Println(info)
}

func TestMinio_UploadByte(t *testing.T) {
	cfg := conf.Minio{}
	minio, err := helper.NewMinio(cfg.Endpoint, cfg.AccessKeyId, cfg.SecretAccessKey, cfg.UseSsl)
	if err != nil {
		panic(err)
	}
	filePath := "/home/lian/Documents/jwz/README.md"
	fp, _ := os.Open(filePath)
	data, _ := io.ReadAll(fp)

	result, err := minio.UploadByte(context.TODO(), cfg.Bucket, data, "dev/README.md")
	if err != nil {
		panic(err)
	}
	fmt.Printf("%+v", result)
}

func TestMinio_UploadByte2(t *testing.T) {
	cfg := conf.Minio{}
	minio, err := helper.NewMinio(cfg.Endpoint, cfg.AccessKeyId, cfg.SecretAccessKey, cfg.UseSsl)
	if err != nil {
		panic(err)
	}
	url := "https://www.biquge.co/files/article/image/0/8/8s.jpg"

	req := helper.NewRequest()
	proxyUrlVar, _ := g.Cfg().Get(context.TODO(), "proxy.url")
	err = req.SetProxy(proxyUrlVar.String())
	if err != nil {
		panic(err)
	}
	resp, _, err := req.Get(url)
	if err != nil {
		panic(err)
	}
	data, _ := io.ReadAll(resp)

	result, err := minio.UploadByte(context.TODO(), cfg.Bucket, data, "8a.jpg")
	if err != nil {
		panic(err)
	}
	fmt.Printf("%+v", result)
}
