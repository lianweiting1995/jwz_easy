package source

import (
	"bytes"
	"context"
	"crypto/md5"
	"crypto/tls"
	"encoding/hex"
	"fmt"
	"io"
	err2 "jwz_easy/app/api/internal/err"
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

	resp, code, err := requestData(ctx, "GET", input.SourcePath, input.IsProxy, nil)
	if err != nil {
		return nil, gerror.Cause(err)
	}
	if code != http.StatusOK {
		return nil, gerror.Cause(err2.HttpRequestFailed)
	}

	var fileName string
	if input.FileName == "" {
		harsher := md5.New()
		_, err = io.WriteString(harsher, string(resp))
		if err != nil {
			return nil, gerror.Cause(err)
		}
		hash := harsher.Sum(nil)
		fileName = hex.EncodeToString(hash)
	} else {
		fileName = input.FileName
	}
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

	parse, err := url.Parse(requestUrl)
	if err != nil {
		return nil, 0, gerror.Cause(err)
	}

	transports := &http.Transport{
		Proxy: nil,
		// 跳过 https 验证
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
	}
	transports.ProxyConnectHeader = http.Header{}
	transports.ProxyConnectHeader.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/123.0.0.0 Safari/537.36")
	transports.ProxyConnectHeader.Set("Host", parse.Host)
	transports.ProxyConnectHeader.Set("Accept", "*/*")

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
		Timeout:   20 * time.Second,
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
	defer func() {
		_ = resp.Body.Close()
	}()

	data, err := io.ReadAll(resp.Body)

	return data, resp.StatusCode, err
}
