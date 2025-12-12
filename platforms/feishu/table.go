package feishu

import (
	"context"

	"github.com/stonehill-2345/go-aitable/core/api"
)

// TableAdapter 飞书表格服务骨架
type TableAdapter struct {
	client *Client
}

// NewTableAdapter 创建表格服务
func NewTableAdapter(client *Client) api.TableService {
	return &TableAdapter{client: client}
}

// CreateTable 占位
func (a *TableAdapter) CreateTable(ctx context.Context, _ *api.CreateTableRequest) (*api.CreateTableResponse, error) {
	return nil, notImplementedError("feishu create table")
}

// GetSheets 占位
func (a *TableAdapter) GetSheets(ctx context.Context, _ *api.GetSheetsRequest) (*api.GetSheetsResponse, error) {
	return nil, notImplementedError("feishu get sheets")
}
