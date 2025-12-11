package httpclient

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"time"

	jsoniter "github.com/json-iterator/go"
	"github.com/stonehill-2345/go-aitable/internal/errors"
)

// Config HTTP客户端配置

type Config struct {
	Timeout    time.Duration
	RetryCount int
	RetryDelay time.Duration
}

// Client HTTP客户端

type Client struct {
	client  *http.Client
	config  Config
}

// NewClient 创建HTTP客户端

func NewClient(config Config) *Client {
	if config.Timeout == 0 {
		config.Timeout = 15 * time.Second
	}
	if config.RetryCount == 0 {
		config.RetryCount = 3
	}
	if config.RetryDelay == 0 {
		config.RetryDelay = 1 * time.Second
	}

	return &Client{
		client: &http.Client{
			Timeout: config.Timeout,
		},
		config: config,
	}
}

// Do 发送HTTP请求

func (c *Client) Do(ctx context.Context, method, url string, headers map[string]string, body interface{}) ([]byte, error) {
	var reqBody []byte
	var err error

	if body != nil {
		reqBody, err = jsoniter.Marshal(body)
		if err != nil {
			return nil, errors.NewInternalError("marshal request body failed", err)
		}
	}

	var resp *http.Response
	for i := 0; i <= c.config.RetryCount; i++ {
		req, err := http.NewRequest(method, url, bytes.NewBuffer(reqBody))
		if err != nil {
			return nil, errors.NewNetworkError("create request failed", err)
		}

		req = req.WithContext(ctx)

		// 设置请求头
		if headers != nil {
			for k, v := range headers {
				req.Header.Set(k, v)
			}
		}

		// 默认添加Content-Type头
		if req.Header.Get("Content-Type") == "" {
			req.Header.Set("Content-Type", "application/json")
		}

		// 发送请求
		resp, err = c.client.Do(req)
		if err == nil && resp.StatusCode < 500 {
			break
		}

		// 重试逻辑
		if i < c.config.RetryCount {
			time.Sleep(c.config.RetryDelay)
			continue
		}

		if err != nil {
			return nil, errors.NewNetworkError("send request failed", err)
		}
	}

	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, errors.NewNetworkError("read response failed", err)
	}

	// 检查HTTP状态码
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, errors.NewAPIError(resp.StatusCode, string(respBody))
	}

	return respBody, nil
}

// Get 发送GET请求

func (c *Client) Get(ctx context.Context, url string, headers map[string]string) ([]byte, error) {
	return c.Do(ctx, http.MethodGet, url, headers, nil)
}

// Post 发送POST请求

func (c *Client) Post(ctx context.Context, url string, headers map[string]string, body interface{}) ([]byte, error) {
	return c.Do(ctx, http.MethodPost, url, headers, body)
}

// Put 发送PUT请求

func (c *Client) Put(ctx context.Context, url string, headers map[string]string, body interface{}) ([]byte, error) {
	return c.Do(ctx, http.MethodPut, url, headers, body)
}

// Delete 发送DELETE请求

func (c *Client) Delete(ctx context.Context, url string, headers map[string]string, body interface{}) ([]byte, error) {
	return c.Do(ctx, http.MethodDelete, url, headers, body)
}
