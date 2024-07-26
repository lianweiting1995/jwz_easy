package template

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"golang.org/x/net/context"
	"io/fs"
	"jwz_easy/app/api/resource"
	"strings"
)

func view(ctx context.Context, req *ghttp.Request, file string, params ...map[string]interface{}) error {
	var content string
	err := fs.WalkDir(resource.Templates, ".", func(path string, d fs.DirEntry, err error) error {
		if d.IsDir() {
			return nil
		} else {
			if err != nil {
				return err
			}
			if strings.HasSuffix(path, file) {
				r, err := fs.ReadFile(resource.Templates, path)
				if err != nil {
					return err
				}
				content = string(r)
				return fs.ErrExist
			}
		}
		return nil
	})
	// 数据渲染填充
	content, err = g.View().ParseContent(ctx, content, params...)
	if err != nil {
		return err
	}
	req.Response.Write(content)

	return nil
}
