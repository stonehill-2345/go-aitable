package dingtalk

import (
	"context"
	"net/http"
	"time"

	"github.com/stonehill-2345/go-aitable/core"
	"github.com/stonehill-2345/go-aitable/core/option"
)

// Client 钉钉 AI 表格客户端骨架
type Client struct {
	config     option.DingTalkConfig
	httpClient *http.Client
}

// NewClient 创建钉钉客户端（占位实现）
func NewClient(config option.DingTalkConfig) (*Client, error) {
	if config.DingTalkDomain == "" {
		config.DingTalkDomain = "https://api.dingtalk.com"
	}
	if config.Timeout == 0 {
		config.Timeout = 15 * time.Second
	}
	if config.AppKey == "" || config.AppSecret == "" {
		return nil, core.NewError(core.ErrCodeInvalidParams, "appKey/appSecret is required")
	}

	httpClient := &http.Client{Timeout: config.Timeout}
	if config.HTTPClient != nil {
		if c, ok := config.HTTPClient.(*http.Client); ok && c != nil {
			httpClient = c
		}
	}

	return &Client{
		config:     config,
		httpClient: httpClient,
	}, nil
}

// notImplementedError 占位错误
func notImplementedError(feature string) error {
	return core.NewError(core.ErrCodePlatformNotSupported, feature+" not implemented yet")
}

// GetRecords 占位实现
func (c *Client) GetRecords(ctx context.Context, _ any) (any, error) {
	return nil, notImplementedError("dingtalk get records")
}

// AddRecords 占位实现
func (c *Client) AddRecords(ctx context.Context, _ any) (any, error) {
	return nil, notImplementedError("dingtalk add records")
}

// UpdateRecords 占位实现
func (c *Client) UpdateRecords(ctx context.Context, _ any) (any, error) {
	return nil, notImplementedError("dingtalk update records")
}

// DeleteRecords 占位实现
func (c *Client) DeleteRecords(ctx context.Context, _ any) (any, error) {
	return nil, notImplementedError("dingtalk delete records")
}

// GetSheets 占位实现
func (c *Client) GetSheets(ctx context.Context, _ any) (any, error) {
	return nil, notImplementedError("dingtalk get sheets")
}

// CreateDoc 占位实现
func (c *Client) CreateDoc(ctx context.Context, _ any) (any, error) {
	return nil, notImplementedError("dingtalk create doc")
}

