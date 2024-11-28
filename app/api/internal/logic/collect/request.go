package collect

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
	"github.com/gogf/gf/v2/frame/g"
	"golang.org/x/net/context"
	"io"
	event2 "jwz_easy/app/api/internal/composer/event"
	"jwz_easy/app/api/internal/event"
	"jwz_easy/app/api/internal/model"
	"math/rand"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

var minUid = 1
var maxUid = 10000

var userAgents = []string{
	"Mozilla/5.0 (Linux; Android 10; MI 8 Build/QKQ1.190828.002; wv) AppleWebKit/537.36 (KHTML, like Gecko) Version/4.0 Chrome/83.0.4103.101 Mobile Safari/537.36 uni-app Html5Plus/1.0 (Immersed/32.363636)",
	"Mozilla/5.0 (Linux; Android 13; Pixel 7) AppleWebKit/537.36 (KHTML, like Gecko) Version/4.0 Chrome/83.0.4103.101 Mobile Safari/537.36 uni-app Html5Plus/1.0 (Immersed/32.363636)",
	"Mozilla/5.0 (Linux; Android 8.0.0; SM-G955U Build/R16NW) AppleWebKit/537.36 (KHTML, like Gecko) Version/4.0 Chrome/83.0.4103.101 Mobile Safari/537.36 uni-app Html5Plus/1.0 (Immersed/32.363636)",
	"Mozilla/5.0 (Linux; Android 13; SM-G981B) AppleWebKit/537.36 (KHTML, like Gecko) Version/4.0 Chrome/83.0.4103.101 Mobile Safari/537.36 uni-app Html5Plus/1.0 (Immersed/32.363636)",
	"Mozilla/5.0 (Linux; Android 9.0; SAMSUNG SM-F900U Build/PPR1.180610.01) AppleWebKit/537.36 (KHTML, like Gecko) Version/4.0 Chrome/83.0.4103.101 Mobile Safari/537.36 uni-app Html5Plus/1.0 (Immersed/32.363636)",
	"Mozilla/5.0 (Linux; Android 8.0.0; SM-G955U Build/R16NW) AppleWebKit/537.36 (KHTML, like Gecko) Version/4.0 Chrome/83.0.4103.101 Mobile Safari/537.36 uni-app Html5Plus/1.0 (Immersed/32.363636)",
	"Mozilla/5.0 (Linux; Android) AppleWebKit/537.36 (KHTML, like Gecko) Version/4.0 Chrome/83.0.4103.101 Mobile Safari/537.36 uni-app Html5Plus/1.0 (Immersed/32.363636)",
	"Mozilla/5.0 (Linux; U; Android 4.0; en-us; GT-I9300 Build/IMM76D) AppleWebKit/537.36 (KHTML, like Gecko) Version/4.0 Chrome/83.0.4103.101 Mobile Safari/537.36 uni-app Html5Plus/1.0 (Immersed/32.363636)",
	"Mozilla/5.0 (Linux; Android 8; MI 5 Build/QKQ1.190828.002; wv) AppleWebKit/537.36 (KHTML, like Gecko) Version/4.0 Chrome/83.0.4103.101 Mobile Safari/537.36 uni-app Html5Plus/1.0 (Immersed/32.363636)",
	"Mozilla/5.0 (Linux; Android 9; MI 6 Build/QKQ1.190828.002; wv) AppleWebKit/537.36 (KHTML, like Gecko) Version/4.0 Chrome/83.0.4103.101 Mobile Safari/537.36 uni-app Html5Plus/1.0 (Immersed/32.363636)",
	"Mozilla/5.0 (Linux; Android 9; MI 7 Build/QKQ1.190828.002; wv) AppleWebKit/537.36 (KHTML, like Gecko) Version/4.0 Chrome/83.0.4103.101 Mobile Safari/537.36 uni-app Html5Plus/1.0 (Immersed/32.363636)",
}

type FlarCfg struct {
	Url string
}

// 浏览器请求参数
type BrownerParams struct {
	Element string // 获取的节点
	Handle  func() // 自定义处理
}

type requestParams struct {
	Body      []byte
	Headers   map[string]string
	IsProxy   bool
	TimeOut   time.Duration
	IsFlar    bool          // 是否启用五秒穿透盾
	IsBrowser bool          // 是否使用浏览器请求
	BP        BrownerParams //  浏览器请求处理参数
	FlarCfg   FlarCfg
	Proxy     string // 代理地址
}

// getUserHeaders 获取采集请求的头
func getUserHeaders() map[string]string {
	headers := map[string]string{
		"Content-Type": "application/json",
	}

	r := rand.New(rand.NewSource(3))
	uid := r.Intn(maxUid-minUid+1) + minUid
	headers["Uid"] = strconv.Itoa(uid)

	agentMaxNumber := len(userAgents)
	agentMinNumber := 0
	r2 := rand.New(rand.NewSource(4))
	agentIndex := r2.Intn(agentMaxNumber-agentMinNumber+1) + agentMinNumber
	userAgent := userAgents[agentIndex]
	headers["User-Agent"] = userAgent

	return headers
}

// requestData 数据请求
//
// method 请求参数，POST 或者 GET
//
// requestUrl 采集链接
//
// body 请求内容
func requestData(ctx context.Context, method string, requestUrl string, params *requestParams) ([]byte, int, error) {
	if params.IsBrowser {
		return toBrowser(ctx, method, requestUrl, params)
	}
	if !params.IsFlar {
		return clientRequest(ctx, method, requestUrl, params)
	} else {
		return flarRequest(ctx, method, requestUrl, params)
	}
}

func clientRequest(ctx context.Context, method string, requestUrl string, params *requestParams) ([]byte, int, error) {
	transports := &http.Transport{
		Proxy: nil,
		// 跳过 https 验证
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: true,
		},
	}

	// 获取代理
	cfg, err := g.Cfg().Get(ctx, "proxy.url")
	if err != nil {
		return nil, 0, err
	}
	proxyUrl := cfg.String()
	if params.Proxy != "" {
		proxyUrl = params.Proxy
	}
	if proxyUrl != "" && params.IsProxy {
		urlProxy, err := url.Parse(proxyUrl)
		if err != nil {
			return nil, 0, err
		}
		transports.Proxy = http.ProxyURL(urlProxy)
	}
	var timeOut time.Duration
	if params.TimeOut == 0 {
		timeOut = 2 * time.Second
	} else {
		timeOut = params.TimeOut
	}

	var request *http.Request
	if params.Body != nil {
		request, err = http.NewRequestWithContext(ctx, method, requestUrl, bytes.NewBuffer(params.Body))
	} else {
		request, err = http.NewRequestWithContext(ctx, method, requestUrl, nil)
	}

	if err != nil {
		return nil, 0, err
	}
	if params.Headers != nil {
		transports.ProxyConnectHeader = http.Header{}
		for key, val := range params.Headers {
			request.Header.Set(key, val)
			transports.ProxyConnectHeader.Set(key, val)
		}
	} else {
		transports.ProxyConnectHeader = nil
	}

	client := http.Client{
		Transport: transports,
		Timeout:   timeOut,
	}

	resp, err := client.Do(request)

	if err != nil {
		//if errors.Is(err, io.EOF) {
		//	err = err2.ProxyErr
		//}
		return nil, 0, err
	}

	// 添加请求统计事件
	_ = event2.NewEvent().Process(event.RequestCollectWebEvent, event.RequestCollectWebPayload{
		Url:  requestUrl,
		Code: resp.StatusCode,
	}, false)

	defer func() {
		_ = resp.Body.Close()
	}()

	data, err := io.ReadAll(resp.Body)

	return data, resp.StatusCode, err
}

func flarRequest(ctx context.Context, method string, requestUrl string, params *requestParams) ([]byte, int, error) {
	flarCfg := params.FlarCfg

	var timeOut time.Duration
	if params.TimeOut == 0 {
		timeOut = 2 * time.Second
	} else {
		timeOut = params.TimeOut
	}

	postParams := map[string]any{
		"maxTimeout": timeOut,
		"url":        requestUrl,
		"cmd":        "request.get",
	}

	// 获取代理
	cfg, err := g.Cfg().Get(ctx, "proxy.url")
	if err != nil {
		return nil, 0, err
	}
	proxyUrl := cfg.String()
	if params.Proxy != "" {
		proxyUrl = params.Proxy
	}
	if proxyUrl != "" && params.IsProxy {
		postParams["proxy"] = map[string]any{
			"url": proxyUrl,
		}
	}

	postParamsByte, err := json.Marshal(postParams)
	if err != nil {
		return nil, 0, err
	}

	request, err := http.NewRequest("POST", flarCfg.Url, bytes.NewBuffer(postParamsByte))
	if err != nil {
		return nil, 0, err
	}
	request.Header.Set("Content-Type", "application/json")

	client := http.Client{
		Timeout: timeOut,
	}

	resp, err := client.Do(request)
	if err != nil {
		return nil, 0, err
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	result, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, 0, err
	}

	type flarStruct struct {
		Status   string `json:"status"`
		Message  string `json:"message"`
		Solution struct {
			Url     string `json:"url"`
			Status  int    `json:"status"`
			Cookies []struct {
				Domain   string `json:"domain"`
				HttpOnly bool   `json:"httpOnly"`
				Name     string `json:"name"`
				Path     string `json:"path"`
				SameSite string `json:"sameSite"`
				Secure   bool   `json:"secure"`
				Value    string `json:"value"`
			} `json:"cookies"`
			UserAgent      string `json:"userAgent"`
			Response       string `json:"response"`
			StartTimestamp int64  `json:"startTimestamp"`
			EndTimestamp   int64  `json:"endTimestamp"`
			Version        string `json:"version"`
		} `json:"solution"`
	}
	var fs flarStruct

	err = json.Unmarshal(result, &fs)
	if err != nil {
		return nil, 0, err
	}

	return []byte(fs.Solution.Response), 200, nil
}

type reqParams struct {
	CR         model.CollectWebCustomRule
	IsProxy    bool
	requestUrl string
	Proxy      string
}

// toRequestWeb 请求站点信息
func toRequestWeb(ctx context.Context, p reqParams) ([]byte, int, error) {
	var flarCfg FlarCfg
	if p.CR.IsFlar {
		flarVar, err := g.Cfg().Get(ctx, "flar_url")
		if err != nil {
			return nil, 0, err
		}
		flarCfg.Url = flarVar.String()
	}

	// 设置超时时间
	var timeout time.Duration
	if p.CR.Timeout > 0 {
		timeout = p.CR.Timeout * time.Second
	} else {
		timeout = 5 * time.Second
	}

	parse, err := url.Parse(p.requestUrl)
	if err != nil {
		return nil, 0, err
	}

	return requestData(ctx, http.MethodGet, p.requestUrl, &requestParams{
		Headers: map[string]string{
			"User-Agent": "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/123.0.0.0 Safari/537.36",
			"Host":       parse.Host,
			"Accept":     "*/*",
		},
		IsProxy:   p.IsProxy,
		TimeOut:   timeout,
		IsFlar:    p.CR.IsFlar,
		FlarCfg:   flarCfg,
		Proxy:     p.Proxy,
		IsBrowser: p.CR.Browser.Status,
		BP: BrownerParams{
			Element: p.CR.Browser.Element,
		},
	})
}

func toBrowser(ctx context.Context, method string, requestUrl string, params *requestParams) (body []byte, code int, err error) {
	code = http.StatusOK
	la := launcher.New().NoSandbox(true).
		Headless(true).
		Delete("user-data-dir").           // 禁用用户数据目录
		Set("disk-cache-dir", "/dev/null") // 禁用磁盘缓存
	// 获取代理
	proxyUrl := g.Cfg().MustGet(ctx, "proxy.url").String()
	if params.Proxy != "" {
		proxyUrl = params.Proxy
	}
	if proxyUrl != "" && params.IsProxy {
		la = la.Proxy(proxyUrl)
	}

	// 配置浏览器启动选项
	browser := rod.New().ControlURL(la.MustLaunch()).MustConnect()
	// 关闭浏览器
	defer browser.MustClose()
	page := browser.MustPage(requestUrl).MustWaitLoad()

	html := page.MustHTML()

	return []byte(html), code, nil
}
