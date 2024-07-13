package source

import (
	"bytes"
	"context"
	"crypto/md5"
	"crypto/tls"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"

	"jwz_easy/app/api/internal/composer/storage"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"
)

func init() {
	service.RegisterSource(New())
}

func New() service.ISource {
	return &sSource{}
}

type sSource struct {
}

// Download 下载资源
func (s *sSource) Download(ctx context.Context, input model.DownloadInput) (*model.DownloadOutput, error) {
	local := storage.NewILocal()

	resp, _, err := requestData(ctx, "GET", input.SourcePath, input.IsProxy, nil)
	if err != nil {
		return nil, gerror.Cause(err)
	}

	hasher := md5.New()
	io.WriteString(hasher, string(resp))
	hash := hasher.Sum(nil)
	fileName := hex.EncodeToString(hash)

	err = local.Save(ctx, bytes.NewBuffer(resp), fmt.Sprintf("%s/%s", input.SavePath, fileName))
	if err != nil {
		return nil, gerror.Cause(err)
	}

	return &model.DownloadOutput{
		SavePath:     input.SavePath,
		SaveFileName: fileName,
	}, nil
}

// requestData 数据请求
// method 请求参数，POST 或者 GET
// requestUrl 采集链接 \n
// body 请求提
func requestData(ctx context.Context, method string, requestUrl string, isProxy bool, body []byte) ([]byte, int, error) {
	var err error
	transports := &http.Transport{
		Proxy: nil,
		// 跳过 https 验证
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
	}

	// 是否开启代理
	if isProxy {
		cfg, err := g.Cfg().Get(ctx, "proxy.url")
		if err != nil {
			return nil, 0, err
		}
		proxyUrl := cfg.String()
		if proxyUrl != "" {
			urlProxy, err := url.Parse(proxyUrl)
			if err != nil {
				return nil, 0, err
			}
			transports.Proxy = http.ProxyURL(urlProxy)
		}
	}

	client := http.Client{
		Transport: transports,
		Timeout:   3 * time.Second,
	}

	var request *http.Request
	if body != nil {
		request, err = http.NewRequestWithContext(ctx, method, requestUrl, bytes.NewBuffer(body))
	} else {
		request, err = http.NewRequestWithContext(ctx, method, requestUrl, nil)
	}

	if err != nil {
		return nil, 0, err
	}

	resp, err := client.Do(request)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)

	return data, resp.StatusCode, err
}
