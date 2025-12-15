package api

import (
	"context"

	"github.com/stonehill-2345/go-aitable/core"
	"github.com/stonehill-2345/go-aitable/core/option"
)

// Client 统一AI表格客户端，封装了平台适配器，提供统一的API接口
//
// Client是SDK的核心组件，负责管理平台适配器并提供统一的API访问入口
//
// 用法示例:
//
//	// 创建客户端
//	// client, err := api.NewClient(ctx, 
//	//     option.WithPlatform(core.PlatformWeCom),
//	//     option.WithWeComConfig(wecomConfig))
//	// if err != nil {
//	//     log.Fatal(err)
//	// }
//
//	// 获取表格服务
//	// tableService, err := client.GetTableService()
//	// if err != nil {
//	//     log.Fatal(err)
//	// }
//
//	// 获取记录服务
//	// recordService, err := client.GetRecordService()
//	// if err != nil {
//	//     log.Fatal(err)
//	// }
type Client struct {
	platform core.Platform
	adapter  PlatformAdapter
}

// NewClient 创建统一AI表格客户端
//
// 参数:
//
//	ctx - 上下文
//	opts - 配置选项列表
//
// 返回:
//
//	*Client - 统一AI表格客户端实例
//	err - 错误信息
//
// 用法示例:
//
//	// client, err := api.NewClient(ctx, 
//	//     option.WithPlatform(core.PlatformWeCom),
//	//     option.WithWeComConfig(wecomConfig))
//	// if err != nil {
//	//     log.Fatal(err)
//	// }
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

// GetTableService 获取表格服务实例，用于表格相关操作
//
// 返回:
//
//	TableService - 表格服务实例
//	err - 错误信息
//
// 用法示例:
//
//	// tableService, err := client.GetTableService()
//	// if err != nil {
//	//     log.Fatal(err)
//	// }
func (c *Client) GetTableService() (TableService, error) {
	return c.adapter.GetTableService()
}

// GetRecordService 获取记录服务实例，用于记录相关操作
//
// 返回:
//
//	RecordService[core.BusinessModel] - 记录服务实例
//	err - 错误信息
//
// 用法示例:
//
//	// recordService, err := client.GetRecordService()
//	// if err != nil {
//	//     log.Fatal(err)
//	// }
func (c *Client) GetRecordService() (RecordService[core.BusinessModel], error) {
	return c.adapter.GetRecordService()
}



// GetGenericRecordServiceFromClient 从客户端获取泛型记录服务实例
//
// 泛型参数 T 为业务模型，必须实现 core.BusinessModel 接口
//
// 参数:
//
//	client - 统一AI表格客户端实例
//
// 返回:
//
//	RecordService[T] - 泛型记录服务实例
//	err - 错误信息
//
// 用法示例:
//
//	// 从客户端获取泛型记录服务
//	// recordService, err := api.GetGenericRecordServiceFromClient[Product](client)
//	// if err != nil {
//	//     log.Fatal(err)
//	// }
func GetGenericRecordServiceFromClient[T core.BusinessModel](client *Client) (RecordService[T], error) {
	// 尝试转换现有记录服务
	originalService, err := client.adapter.GetRecordService()
	if err != nil {
		return nil, err
	}

	return originalService.(RecordService[T]), nil
}

// GetPlatform 获取客户端使用的平台类型
//
// 返回:
//
//	core.Platform - 平台类型
//
// 用法示例:
//
//	// platform := client.GetPlatform()
//	// fmt.Printf("客户端使用的平台: %s\n", platform)
func (c *Client) GetPlatform() core.Platform {
	return c.platform
}

// GetAdapter 获取客户端使用的平台适配器
//
// 返回:
//
//	PlatformAdapter - 平台适配器实例
//
// 用法示例:
//
//	// adapter := client.GetAdapter()
//	// 可以根据适配器类型进行特殊处理
func (c *Client) GetAdapter() PlatformAdapter {
	return c.adapter
}

// 全局平台注册表，用于管理所有支持的平台适配器
var platformRegistry = NewPlatformRegistry()

// RegisterPlatform 注册平台适配器工厂
//
// 参数:
//
//	platform - 平台类型
//	creator - 适配器工厂函数
//
// 用法示例:
//
//	// 注册企微适配器
//	// api.RegisterPlatform(core.PlatformWeCom, NewWeComAdapter)
func RegisterPlatform(platform core.Platform, creator AdapterCreator) {
	platformRegistry.Register(platform, creator)
}