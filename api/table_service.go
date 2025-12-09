package api

import (
	"context"
)

// CreateTableResponse 创建表格响应
type CreateTableResponse struct {
	// DocID 新建文档的docid
	DocID string `json:"docid"`
	// URL 新建文档的访问链接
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

// TableService 表格服务接口
type TableService interface {
	// CreateTable 创建表格
	// docName: 表格名称
	// docType: 文档类型，3:文档 4:表格 10:智能表格
	// adminUsers: 文档管理员userid列表
	// 返回值: 创建表格响应、错误
	CreateTable(ctx context.Context, docName string, docType int, adminUsers []string) (*CreateTableResponse, error)

	// GetSheets 查询子表
	// docID: 文档ID
	// sheetID: 指定子表ID查询，可选
	// needAllTypeSheet: 是否获取所有类型子表，true时可获取包含仪表盘和说明页在内的所有类型的子表
	// 返回值: 子表信息列表、错误
	GetSheets(ctx context.Context, docID string, sheetID string, needAllTypeSheet bool) ([]SheetInfo, error)
}
