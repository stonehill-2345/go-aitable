// Package aitable 统一AI表格对接SDK，支持企微智能表、飞书多维表格、钉钉AI表格
package aitable

import (
	"context"

	"github.com/stonehill-2345/go-aitable/core"
	"github.com/stonehill-2345/go-aitable/core/api"
	"github.com/stonehill-2345/go-aitable/core/option"

	// 导入平台适配器包，触发init()函数注册平台
	_ "github.com/stonehill-2345/go-aitable/platforms/dingtalk/adapter"
	_ "github.com/stonehill-2345/go-aitable/platforms/feishu/adapter"
	wecomAdapter "github.com/stonehill-2345/go-aitable/platforms/wecom/adapter"
)

// 平台类型常量定义
const (
	// PlatformWeCom 企微智能表
	PlatformWeCom Platform = "wecom"
	// PlatformFeishu 飞书多维表格
	PlatformFeishu Platform = "feishu"
	// PlatformDingTalk 钉钉AI表格
	PlatformDingTalk Platform = "dingtalk"
)

// Platform 平台类型，支持企微、飞书、钉钉
//
// 用法示例:
//
//	// 创建企微客户端
//	client, err := aitable.NewClient(ctx, aitable.WithPlatform(aitable.PlatformWeCom))
type Platform = core.Platform

// BusinessModel 业务模型约束，所有业务结构体必须实现该接口
//
// 用法示例:
//
//	// 定义业务模型
//	type Product struct {
//		RecordID string `json:"record_id"`
//		Name     string `json:"name"`
//		Price    float64 `json:"price"`
//	}
//
//	// 实现BusinessModel接口
//	func (p *Product) GetRecordID() string { return p.RecordID }
//	func (p *Product) SetRecordID(id string) { p.RecordID = id }
//	func (p *Product) IsBusinessModel() {}
type BusinessModel = core.BusinessModel

// TableService 表格服务接口，提供表格相关操作
//
// 用法示例:
//
//	tableService, err := client.GetTableService()
//	if err != nil {
//		log.Fatal(err)
//	}
type TableService = api.TableService

// Client 统一AI表格客户端，支持多平台对接
//
// 用法示例:
//
//	// 创建客户端
//	client, err := aitable.NewClient(ctx, aitable.WithPlatform(aitable.PlatformWeCom))
//	if err != nil {
//		log.Fatal(err)
//	}
type Client struct {
	client *api.Client
}

// NewClient 创建统一AI表格客户端
//
// 参数:
//
//	ctx - 上下文
//	opts - 客户端配置选项
//
// 返回:
//
//	*Client - 统一AI表格客户端实例
//	err - 错误信息
//
// 用法示例:
//
//	// 创建企微客户端
//	client, err := aitable.NewClient(ctx,
//		aitable.WithPlatform(aitable.PlatformWeCom),
//		aitable.WithWeComConfig(wecomConfig))
//	if err != nil {
//		log.Fatal(err)
//	}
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
//
// 返回:
//
//	TableService - 表格服务实例
//	err - 错误信息
//
// 用法示例:
//
//	tableService, err := client.GetTableService()
//	if err != nil {
//		log.Fatal(err)
//	}
func (c *Client) GetTableService() (TableService, error) {
	return c.client.GetTableService()
}

// GetRecordService 从客户端获取泛型记录服务实例
//
// 参数:
//
//	client - 统一AI表格客户端实例
//
// 返回:
//
//	api.RecordService[T] - 泛型记录服务实例
//	err - 错误信息
//
// 用法示例:
//
//	// 从客户端获取泛型记录服务
//	recordService, err := aitable.GetRecordService[Product](client)
//	if err != nil {
//		log.Fatal(err)
//	}
func GetRecordService[T core.BusinessModel](client *Client) (api.RecordService[T], error) {
	// 对企微平台进行特殊处理，解决泛型类型转换问题
	if client.client.GetPlatform() == PlatformWeCom {
		// 获取企微客户端配置
		adapter, ok := client.client.GetAdapter().(*wecomAdapter.WeComAdapter)
		if !ok {
			return nil, core.NewError(core.ErrCodeInvalidParams, "invalid wecom adapter")
		}

		// 使用企微客户端直接创建泛型记录适配器
		return wecomAdapter.GetGenericRecordAdapter[T](adapter.GetClient()), nil
	}

	// 其他平台使用默认方式
	return api.GetGenericRecordServiceFromClient[T](client.client)
}
