package helper

import (
	"bytes"
	"context"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"io"
	"net/http"
	"os"
)

type Minio struct {
	client *minio.Client
}

func (m *Minio) SyncUrl(ctx context.Context, location, bucketName, url, savePath string) error {
	//TODO implement me
	panic("implement me")
}

// Upload 上传字节数据
// buketName 存储桶的位置
// sourcePath 要上传的文件路径
// savePath 保存的路径，例如：dev/a.jpg
func (m *Minio) Upload(ctx context.Context, bucketName, sourcePath, savePath string) (*minio.UploadInfo, error) {
	fp, err := os.Open(sourcePath)
	if err != nil {
		return nil, err
	}
	data, err := io.ReadAll(fp)
	if err != nil {
		return nil, err
	}
	return m.UploadByte(ctx, bucketName, data, savePath)
}

// UploadByte 上传字节数据
// buketName 存储桶的位置
// source 要上传的文件
// savePath 保存的路径，例如：dev/a.jpg
func (m *Minio) UploadByte(ctx context.Context, buketName string, source []byte, savePath string) (*minio.UploadInfo, error) {
	info, err := m.client.PutObject(ctx, buketName, savePath, bytes.NewBuffer(source), int64(len(source)), minio.PutObjectOptions{
		ContentType: getFileType(source),
	})

	return &info, err
}

func getFileType(data []byte) string {
	return http.DetectContentType(data)
}

type IMinio interface {
	Upload(ctx context.Context, bucketName, sourcePath, savePath string) (*minio.UploadInfo, error)
	UploadByte(ctx context.Context, buketName string, source []byte, savePath string) (*minio.UploadInfo, error)
}

func NewMinio(endpoint string, accessKey string, secretAccess string, useSsl bool) (IMinio, error) {
	client, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKey, secretAccess, ""),
		Secure: useSsl,
	})
	if err != nil {
		return nil, err
	}
	return &Minio{
		client,
	}, nil
}
