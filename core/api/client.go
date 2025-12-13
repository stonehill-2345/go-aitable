package api

import (
	"context"

	"github.com/stonehill-2345/go-aitable/core"
	"github.com/stonehill-2345/go-aitable/core/option"
)

// Client 统一AI表格客户端
type Client struct {
	platform core.Platform
	adapter  PlatformAdapter
}

// NewClient 创建统一AI表格客户端
func NewClient(ctx context.Context, opts ...option.Option) (*Client, error) {
	options := &option.Options{}
	for _, opt := range opts {
		opt(options)
	}

	// 验证选项有效性
	if err := options.Validate(); err != nil {
		return nil, err
	}

	platform := core.Platform(options.Platform)
	creator, ok := platformRegistry.GetCreator(platform)
	if !ok {
		return nil, core.NewError(core.ErrCodePlatformNotSupported, "platform not supported")
	}

	adapter, err := creator(ctx, options.Config)
	if err != nil {
		return nil, err
	}

	return &Client{
		platform: platform,
		adapter:  adapter,
	}, nil
}

// GetTableService 获取表格服务实例
func (c *Client) GetTableService() (TableService, error) {
	return c.adapter.GetTableService()
}

// GetRecordService 获取记录服务实例
func (c *Client) GetRecordService() (RecordService[core.BusinessModel], error) {
	return c.adapter.GetRecordService()
}

// GetPlatform 获取客户端使用的平台
func (c *Client) GetPlatform() core.Platform {
	return c.platform
}

// GetAdapter 获取客户端使用的适配器
func (c *Client) GetAdapter() PlatformAdapter {
	return c.adapter
}

// 全局平台注册表
var platformRegistry = NewPlatformRegistry()

// RegisterPlatform 注册平台
func RegisterPlatform(platform core.Platform, creator AdapterCreator) {
	platformRegistry.Register(platform, creator)
}
