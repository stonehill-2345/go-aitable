package aitable

import (
	"context"
	"fmt"

	"github.com/stonehill-2345/go-aitable/api"
	"github.com/stonehill-2345/go-aitable/model"
	"github.com/stonehill-2345/go-aitable/option"
	wecomProvider "github.com/stonehill-2345/go-aitable/provider/wecom"
)

// Platform 表格服务平台类型
type Platform string

const (
	// PlatformWeCom 企微智能表
	PlatformWeCom Platform = "wecom"
	// PlatformFeishu 飞书多维表格
	PlatformFeishu Platform = "feishu"
	// PlatformDingTalk 钉钉AI表格
	PlatformDingTalk Platform = "dingtalk"
)

// Client 统一AI表格客户端
type Client struct {
	platform Platform
	config   any
}

// NewClient 创建统一AI表格客户端
func NewClient(ctx context.Context, opts ...option.Option) (*Client, error) {
	options := &option.Options{}
	for _, opt := range opts {
		opt(options)
	}

	return &Client{
		platform: Platform(options.Platform),
		config:   options.Config,
	}, nil
}

// GetRecordService 获取记录服务实例
func (c *Client) GetRecordService() (api.RecordService[*model.StandardRecord], error) {
	// 根据平台类型创建相应的服务实例
	switch c.platform {
	case PlatformWeCom:
		// 检查配置类型
		wecomConfig, ok := c.config.(*option.WeComConfig)
		if !ok {
			return nil, fmt.Errorf("invalid config type for wecom platform")
		}
		// 创建企微客户端
		wecomClient, err := wecomProvider.NewClient(*wecomConfig)
		if err != nil {
			return nil, err
		}
		// 创建并返回泛型记录服务
		return wecomProvider.NewRecordService[*model.StandardRecord](wecomClient), nil
	case PlatformFeishu:
		return nil, fmt.Errorf("feishu platform not implemented yet")
	case PlatformDingTalk:
		return nil, fmt.Errorf("dingtalk platform not implemented yet")
	default:
		return nil, fmt.Errorf("unsupported platform: %s", c.platform)
	}
}

// GetTableService 获取表格服务实例
func (c *Client) GetTableService() (api.TableService, error) {
	// 根据平台类型创建相应的服务实例
	switch c.platform {
	case PlatformWeCom:
		// 检查配置类型
		wecomConfig, ok := c.config.(*option.WeComConfig)
		if !ok {
			return nil, fmt.Errorf("invalid config type for wecom platform")
		}
		// 创建企微客户端
		wecomClient, err := wecomProvider.NewClient(*wecomConfig)
		if err != nil {
			return nil, err
		}
		// 创建并返回表格服务
		return wecomProvider.NewTableService(wecomClient), nil
	case PlatformFeishu:
		return nil, fmt.Errorf("feishu platform not implemented yet")
	case PlatformDingTalk:
		return nil, fmt.Errorf("dingtalk platform not implemented yet")
	default:
		return nil, fmt.Errorf("unsupported platform: %s", c.platform)
	}
}

// GetGenericRecordService 获取泛型记录服务实例
func GetGenericRecordService[T model.BusinessModel](ctx context.Context, opts ...option.Option) (api.RecordService[T], error) {
	client, err := NewClient(ctx, opts...)
	if err != nil {
		return nil, err
	}

	return GetRecordServiceFromClient[T](client)
}

// GetRecordServiceFromClient 从现有客户端获取泛型记录服务实例
// 这是核心功能，允许用户直接使用自定义业务模型
func GetRecordServiceFromClient[T model.BusinessModel](client *Client) (api.RecordService[T], error) {
	// 根据平台类型创建相应的服务实例
	switch client.platform {
	case PlatformWeCom:
		// 检查配置类型
		wecomConfig, ok := client.config.(*option.WeComConfig)
		if !ok {
			return nil, fmt.Errorf("invalid config type for wecom platform")
		}
		// 创建企微客户端
		wecomClient, err := wecomProvider.NewClient(*wecomConfig)
		if err != nil {
			return nil, err
		}
		// 创建并返回泛型记录服务
		return wecomProvider.NewRecordService[T](wecomClient), nil
	case PlatformFeishu:
		return nil, fmt.Errorf("feishu platform not implemented yet")
	case PlatformDingTalk:
		return nil, fmt.Errorf("dingtalk platform not implemented yet")
	default:
		return nil, fmt.Errorf("unsupported platform: %s", client.platform)
	}
}
