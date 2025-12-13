package aitable

import (
	"context"

	"github.com/stonehill-2345/go-aitable/core"
	"github.com/stonehill-2345/go-aitable/core/api"
	"github.com/stonehill-2345/go-aitable/core/option"
	"github.com/stonehill-2345/go-aitable/platforms/wecom"
	wecomAdapter "github.com/stonehill-2345/go-aitable/platforms/wecom/adapter"

	// 导入平台适配器包，触发init()函数注册平台
	_ "github.com/stonehill-2345/go-aitable/platforms/dingtalk/adapter"
	_ "github.com/stonehill-2345/go-aitable/platforms/feishu/adapter"
)

// 导出核心类型和常量
const (
	PlatformWeCom    = core.PlatformWeCom
	PlatformFeishu   = core.PlatformFeishu
	PlatformDingTalk = core.PlatformDingTalk
)

type Platform = core.Platform

type BusinessModel = core.BusinessModel

type TableService = api.TableService

// Client 统一AI表格客户端
type Client struct {
	client *api.Client
}

// NewClient 创建统一AI表格客户端
func NewClient(ctx context.Context, opts ...option.Option) (*Client, error) {
	// 使用core.NewClient创建客户端
	coreClient, err := api.NewClient(ctx, opts...)
	if err != nil {
		return nil, err
	}

	return &Client{
		client: coreClient,
	}, nil
}

// GetTableService 获取表格服务实例
func (c *Client) GetTableService() (TableService, error) {
	return c.client.GetTableService()
}

// GetRecordService 获取记录服务实例
func (c *Client) GetRecordService() (api.RecordService[core.BusinessModel], error) {
	return c.client.GetRecordService()
}

// GetRecordService 获取泛型记录服务实例
func GetRecordService[T core.BusinessModel](ctx context.Context, opts ...option.Option) (api.RecordService[T], error) {
	// 创建options
	options := &option.Options{}
	for _, opt := range opts {
		opt(options)
	}

	// 验证选项有效性
	if err := options.Validate(); err != nil {
		return nil, err
	}

	platform := core.Platform(options.Platform)

	// 根据平台类型创建对应的泛型记录服务
	switch platform {
	case PlatformWeCom:
		wecomConfig, ok := options.Config.(*option.WeComConfig)
		if !ok {
			return nil, core.NewError(core.ErrCodeInvalidParams, "invalid wecom config")
		}

		// 创建企微客户端
		client, err := wecom.NewClient(*wecomConfig)
		if err != nil {
			return nil, err
		}

		// 直接创建泛型记录适配器
		return wecomAdapter.GetGenericRecordAdapter[T](client), nil
	default:
		// 其他平台使用默认方式
		coreClient, err := api.NewClient(ctx, opts...)
		if err != nil {
			return nil, err
		}

		// 获取原始记录服务
		originalService, err := coreClient.GetRecordService()
		if err != nil {
			return nil, err
		}

		// 类型断言转换
		return originalService.(api.RecordService[T]), nil
	}
}

// GetRecordServiceFromClient 从客户端获取泛型记录服务实例
func GetRecordServiceFromClient[T core.BusinessModel](client *Client) (api.RecordService[T], error) {
	// 获取原始记录服务
	originalService, err := client.client.GetRecordService()
	if err != nil {
		return nil, err
	}

	// 企微平台特殊处理
	if client.client.GetPlatform() == PlatformWeCom {
		// 获取企微客户端配置
		adapter, ok := client.client.GetAdapter().(*wecomAdapter.WeComAdapter)
		if !ok {
			return nil, core.NewError(core.ErrCodeInvalidParams, "invalid wecom adapter")
		}

		// 使用企微客户端直接创建泛型记录适配器
		return wecomAdapter.GetGenericRecordAdapter[T](adapter.GetClient()), nil
	}

	// 其他平台使用类型断言转换
	return originalService.(api.RecordService[T]), nil
}
