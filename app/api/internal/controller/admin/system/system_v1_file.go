package system

import (
	"context"
	v1 "jwz_easy/app/api/admin/system/v1"
	"net/http"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

func (c *ControllerV1) File(ctx context.Context, req *v1.FileReq) (res *v1.FileRes, err error) {
	f := ghttp.RequestFromCtx(ctx).GetUploadFile("data")
	if f == nil {
		return nil, gerror.New("upload file failed")
	}

	fp, err := f.Open()
	if err != nil {
		return nil, err
	}
	buffer := make([]byte, 52)
	_, err = fp.Read(buffer)
	if err != nil {
		return nil, err
	}
	contentType := http.DetectContentType(buffer)

	var releatePath string

	switch req.Type {
	case 1: // 保存文件图片
		// 判断文件类型
		fileTypes := strings.Split(contentType, "/")
		if len(fileTypes) < 2 || fileTypes[0] != "image" {
			return nil, gerror.New("invalid file type")
		}
		// 文件保存
		fileName, err := f.Save(g.Cfg().MustGet(ctx, "file.path").String()+"/image", true)
		if err == nil {
			releatePath = g.Cfg().MustGet(ctx, "file.domain").String() + "/image/" + fileName
		}
	default:
		err = gerror.New("invalid type")
	}

	return &v1.FileRes{
		Path: releatePath,
	}, err
}
