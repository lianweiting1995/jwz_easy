package helper

import (
	"bytes"
	"crypto/tls"
	"errors"
	"io"
	"net/http"
	"net/url"
	"time"
)

var (
	errServerInter = errors.New("请求状态异常")
)

type Request struct {
	header  map[string]string
	proxy   *url.URL
	client  *http.Client
	timeout time.Duration
}

func (r *Request) SetHeader(headers map[string]string) {
	r.header = headers
}

// Get Get请求
func (r *Request) Get(uri string) (io.Reader, int, error) {
	content, code, err := r.Content(uri)
	if err != nil {
		return nil, code, err
	}
	return bytes.NewBuffer(content), 0, nil
}

// Content 获取内容
func (r *Request) Content(uri string) ([]byte, int, error) {
	// 设置客户端
	r.configClient()
	// 设置header头里的域名
	err := r.setHeaderHost(uri)
	if err != nil {
		return nil, 0, err
	}

	req, err := http.NewRequest("GET", uri, nil)
	if err != nil {
		return nil, 0, err
	}
	resp, err := r.request(req)
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return nil, resp.StatusCode, errServerInter
	}

	result, err := io.ReadAll(resp.Body)

	return result, http.StatusOK, err
}

func (r *Request) Head(uri string) error {
	// 设置客户端
	r.configClient()
	// 设置header头里的域名
	err := r.setHeaderHost(uri)
	if err != nil {
		return err
	}
	req, err := http.NewRequest("HEAD", uri, nil)
	if err != nil {
		return err
	}
	resp, err := r.request(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return errServerInter
	}

	return nil
}

// SetProxy 设置代理
func (r *Request) SetProxy(rawUrl string) error {
	proxyUri, err := url.Parse(rawUrl)
	if err != nil {
		return err
	}
	r.proxy = proxyUri

	return nil
}

// SetTimeout 设置超时处理
func (r *Request) SetTimeout(t time.Duration) {
	r.timeout = t
}

func NewRequest() *Request {
	return &Request{
		header: map[string]string{
			//"host":                      domain,
			"cache-control":             "max-age=0",
			"sec-ch-ua":                 "\"Chromium\";v=\"118\", \"Google Chrome\";v=\"118\", \"Not=A?Brand\";v=\"99\"",
			"sec-ch-ua-mobile":          "?0",
			"sec-ch-ua-platform":        "\"macOS\"",
			"dnt":                       "1",
			"upgrade-insecure-requests": "1",
			"user-agent":                "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/118.0.0.0 Safari/537.36",
			"accept":                    "text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,image/apng,*/*;q=0.8,application/signed-exchange;v=b3;q=0.7",
			"sec-fetch-site":            "none",
			"sec-fetch-mode":            "navigate",
			"sec-fetch-user":            "?1",
			"sec-fetch-dest":            "document",
			"accept-language":           "zh-CN,zh;q=0.9",
			"content-type":              "text/html; charset=UTF-8",
		},
	}
}

// getHost 获取域名
func getHost(uri string) (string, error) {
	uriParse, err := url.Parse(uri)
	if err != nil {
		return "", err
	}
	domain := uriParse.Host
	if uriParse.Scheme == "https" {
		domain += ":443"
	}

	return domain, nil
}

// configClient 配置客户端
func (r *Request) configClient() {
	r.client = &http.Client{
		Transport: &http.Transport{
			// 跳过 https 验证
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
			Proxy:           http.ProxyURL(r.proxy),
		},
		Timeout: r.timeout,
	}
}

// setHeaderHost 设置host
func (r *Request) setHeaderHost(uri string) error {
	host, err := getHost(uri)
	if err != nil {
		return err
	}
	r.header["host"] = host

	return nil
}

// request 发起请求
func (r *Request) request(req *http.Request) (*http.Response, error) {
	for key, value := range r.header {
		req.Header.Add(key, value)
	}

	resp, err := r.client.Do(req)
	if err != nil {
		return nil, err
	}

	return resp, nil
}
