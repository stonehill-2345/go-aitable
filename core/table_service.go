package core

import (
	"context"
)

// TableInfo 表格信息
type TableInfo struct {
	// DocID 文档ID (企微docid仅在创建时返回，需要开发者妥善保存)
	DocID string `json:"docid"`
	// URL 文档访问链接
	URL string `json:"url"`
}

// SheetInfo 子表信息
type SheetInfo struct {
	// SheetID 子表ID
	SheetID string `json:"sheet_id"`
	// Title 子表名称
	Title string `json:"title"`
	// IsVisible 子表是否可见
	IsVisible bool `json:"is_visible"`
	// Type 子表类型："dashboard" 仪表盘，"external" 说明页，"smartsheet" 智能表
	Type string `json:"type"`
}

// CreateTableRequest 创建表格请求
type CreateTableRequest struct {
	// DocName 表格名称
	DocName string `json:"doc_name"`
	// DocType 文档类型，3:文档 4:表格 10:智能表格
	DocType int `json:"doc_type"`
	// AdminUsers 文档管理员userid列表
	AdminUsers []string `json:"admin_users,omitempty"`
}

// CreateTableResponse 创建表格响应
type CreateTableResponse struct {
	// TableInfo 表格信息
	TableInfo *TableInfo `json:"table_info"`
}

// GetSheetsRequest 查询子表请求
type GetSheetsRequest struct {
	// DocID 文档ID
	DocID string `json:"docid"`
	// SheetID 指定子表ID查询，可选
	SheetID string `json:"sheet_id,omitempty"`
	// NeedAllTypeSheet 是否获取所有类型子表，true时可获取包含仪表盘和说明页在内的所有类型的子表
	NeedAllTypeSheet bool `json:"need_all_type_sheet"`
}

// GetSheetsResponse 查询子表响应
type GetSheetsResponse struct {
	// Sheets 子表信息列表
	Sheets []SheetInfo `json:"sheets"`
}

// TableService 表格服务接口
type TableService interface {
	// CreateTable 创建表格
	// req: 创建表格请求
	// 返回值: 创建表格响应、错误
	CreateTable(ctx context.Context, req *CreateTableRequest) (*CreateTableResponse, error)

	// GetSheets 查询子表
	// req: 查询子表请求
	// 返回值: 查询子表响应、错误
	GetSheets(ctx context.Context, req *GetSheetsRequest) (*GetSheetsResponse, error)
}
