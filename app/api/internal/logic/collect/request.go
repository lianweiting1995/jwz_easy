package collect

import (
	"bytes"
	"crypto/tls"
	"github.com/gogf/gf/v2/frame/g"
	"golang.org/x/net/context"
	"io"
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

// requestData 数据请求
// method 请求参数，POST 或者 GET
// requestUrl 采集链接 \n
// body 请求提
func requestData(ctx context.Context, method string, requestUrl string, body []byte) ([]byte, int, error) {
	transports := &http.Transport{
		Proxy: nil,
		// 跳过 https 验证
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
	}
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

	client := http.Client{
		Transport: transports,
		Timeout:   time.Second,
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
	request.Header.Set("Content-Type", "application/json")
	r := rand.New(rand.NewSource(3))
	uid := r.Intn(maxUid-minUid+1) + minUid
	request.Header.Set("Uid", strconv.Itoa(uid))

	agentMaxNumber := len(userAgents)
	agentMinNumber := 0
	r2 := rand.New(rand.NewSource(4))
	agentIndex := r2.Intn(agentMaxNumber-agentMinNumber+1) + agentMinNumber
	userAgent := userAgents[agentIndex]
	request.Header.Set("User-Agent", userAgent)

	resp, err := client.Do(request)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)

	return data, resp.StatusCode, err
}
