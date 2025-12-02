package core

import (
	"context"
)

// GetRecordsRequest 查询记录请求
type GetRecordsRequest struct {
	DocID   string   `json:"doc_id"`    // 文档ID
	SheetID string   `json:"sheet_id"` // 表格ID
	ViewID  string   `json:"view_id"`  // 视图ID
	Offset  int      `json:"offset"`   // 偏移量
	Limit   int      `json:"limit"`    // 每页数量
	Sort    []Sort   `json:"sort"`     // 排序字段
	Filter  []Filter `json:"filter"`   // 筛选条件
}

// GetRecordsResponse 查询记录响应
type GetRecordsResponse struct {
	Total   int64    `json:"total"`    // 总记录数
	HasMore bool     `json:"has_more"` // 是否还有更多记录
	Next    int      `json:"next"`     // 下一次查询的偏移量
	Records []Record `json:"records"`  // 记录列表
}

// AddRecordsRequest 新增记录请求
type AddRecordsRequest struct {
	DocID   string   `json:"doc_id"`    // 文档ID
	SheetID string   `json:"sheet_id"` // 表格ID
	Records []Record `json:"records"`  // 记录列表
}

// AddRecordsResponse 新增记录响应
type AddRecordsResponse struct {
	Success bool     `json:"success"` // 是否成功
	Records []Record `json:"records"` // 新增的记录列表
}

// UpdateRecordsRequest 更新记录请求
type UpdateRecordsRequest struct {
	DocID   string   `json:"doc_id"`    // 文档ID
	SheetID string   `json:"sheet_id"` // 表格ID
	Records []Record `json:"records"`  // 记录列表
}

// UpdateRecordsResponse 更新记录响应
type UpdateRecordsResponse struct {
	Success bool     `json:"success"` // 是否成功
	Records []Record `json:"records"` // 更新的记录列表
}

// DeleteRecordsRequest 删除记录请求
type DeleteRecordsRequest struct {
	DocID     string   `json:"doc_id"`      // 文档ID
	SheetID   string   `json:"sheet_id"`   // 表格ID
	RecordIDs []string `json:"record_ids"` // 记录ID列表
}

// DeleteRecordsResponse 删除记录响应
type DeleteRecordsResponse struct {
	Success bool `json:"success"` // 是否成功
	Deleted int  `json:"deleted"` // 删除的记录数量
}

// GetTableInfoRequest 获取表格信息请求
type GetTableInfoRequest struct {
	DocID   string `json:"doc_id"`    // 文档ID
	SheetID string `json:"sheet_id"` // 表格ID
}

// Table 表格操作接口
type Table interface {
	// GetRecords 查询记录
	GetRecords(ctx context.Context, req *GetRecordsRequest) (*GetRecordsResponse, error)

	// AddRecords 新增记录
	AddRecords(ctx context.Context, req *AddRecordsRequest) (*AddRecordsResponse, error)

	// UpdateRecords 更新记录
	UpdateRecords(ctx context.Context, req *UpdateRecordsRequest) (*UpdateRecordsResponse, error)

	// DeleteRecords 删除记录
	DeleteRecords(ctx context.Context, req *DeleteRecordsRequest) (*DeleteRecordsResponse, error)

	// GetTableInfo 获取表格信息
	GetTableInfo(ctx context.Context, req *GetTableInfoRequest) (*TableInfo, error)
}
