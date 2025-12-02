package aitable

import (
	"context"
	"fmt"

	"github.com/stonehill-2345/aitable-sdk/core"
	"github.com/stonehill-2345/aitable-sdk/option"
	wecomProvider "github.com/stonehill-2345/aitable-sdk/provider/wecom"
)

// ProviderType 表格服务提供商类型
type ProviderType string

const (
	// ProviderTypeWeCom 企微智能表
	ProviderTypeWeCom ProviderType = "wecom"
	// ProviderTypeFeishu 飞书多维表格
	ProviderTypeFeishu ProviderType = "feishu"
	// ProviderTypeDingTalk 钉钉AI表格
	ProviderTypeDingTalk ProviderType = "dingtalk"
)

// Client 统一AI表格客户端
type Client struct {
	provider ProviderType
	table    core.Table
}

// NewClient 创建统一AI表格客户端
func NewClient(provider ProviderType, opts ...option.Option) (*Client, error) {
	var table core.Table

	switch provider {
	case ProviderTypeWeCom:
		// 创建企微智能表客户端
		wecomClient, err := wecomProvider.NewClient(opts...)
		if err != nil {
			return nil, err
		}
		// 创建企微智能表适配器
		table = wecomProvider.NewTableAdapter(wecomClient)
	case ProviderTypeFeishu:
		// 飞书多维表格客户端实现（待完成）
		return nil, fmt.Errorf("feishu provider not implemented yet")
	case ProviderTypeDingTalk:
		// 钉钉AI表格客户端实现（待完成）
		return nil, fmt.Errorf("dingtalk provider not implemented yet")
	default:
		return nil, fmt.Errorf("unsupported provider type: %s", provider)
	}

	return &Client{
		provider: provider,
		table:    table,
	}, nil
}

// GetTable 获取表格操作接口
func (c *Client) GetTable() core.Table {
	return c.table
}

// GetRecords 查询记录，简化版API
func (c *Client) GetRecords(ctx context.Context, req *core.GetRecordsRequest) (*core.GetRecordsResponse, error) {
	return c.table.GetRecords(ctx, req)
}

// AddRecords 新增记录，简化版API
func (c *Client) AddRecords(ctx context.Context, req *core.AddRecordsRequest) (*core.AddRecordsResponse, error) {
	return c.table.AddRecords(ctx, req)
}

// UpdateRecords 更新记录，简化版API
func (c *Client) UpdateRecords(ctx context.Context, req *core.UpdateRecordsRequest) (*core.UpdateRecordsResponse, error) {
	return c.table.UpdateRecords(ctx, req)
}

// DeleteRecords 删除记录，简化版API
func (c *Client) DeleteRecords(ctx context.Context, req *core.DeleteRecordsRequest) (*core.DeleteRecordsResponse, error) {
	return c.table.DeleteRecords(ctx, req)
}

// GetTableInfo 获取表格信息，简化版API
func (c *Client) GetTableInfo(ctx context.Context, req *core.GetTableInfoRequest) (*core.TableInfo, error) {
	return c.table.GetTableInfo(ctx, req)
}
