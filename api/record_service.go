package api

import (
	"context"

	"github.com/stonehill-2345/go-aitable/model"
)

// GetRecordsRequest 查询记录请求
type GetRecordsRequest struct {
	// DocID 文档ID
	DocID string `json:"docid"`
	// SheetID 子表ID
	SheetID string `json:"sheet_id"`
	// Options 查询选项
	Options *RecordOptions `json:"options,omitempty"`
}

// GetRecordsResponse 查询记录响应
type GetRecordsResponse[T model.BusinessModel] struct {
	// Records 记录列表
	Records []T `json:"records"`
	// Total 总记录数
	Total int64 `json:"total"`
}

// CreateRecordsRequest 创建记录请求
type CreateRecordsRequest[T model.BusinessModel] struct {
	// DocID 文档ID
	DocID string `json:"docid"`
	// SheetID 子表ID
	SheetID string `json:"sheet_id"`
	// Records 要创建的记录列表
	Records []T `json:"records"`
}

// CreateRecordsResponse 创建记录响应
type CreateRecordsResponse struct {
	// RecordIDs 创建的记录ID列表
	RecordIDs []string `json:"record_ids"`
}

// UpdateRecordsRequest 更新记录请求
type UpdateRecordsRequest[T model.BusinessModel] struct {
	// DocID 文档ID
	DocID string `json:"docid"`
	// SheetID 子表ID
	SheetID string `json:"sheet_id"`
	// Records 要更新的记录列表
	Records []T `json:"records"`
}

// DeleteRecordsRequest 删除记录请求
type DeleteRecordsRequest struct {
	// DocID 文档ID
	DocID string `json:"docid"`
	// SheetID 子表ID
	SheetID string `json:"sheet_id"`
	// RecordIDs 要删除的记录ID列表
	RecordIDs []string `json:"record_ids"`
}

// BatchGetByFieldRequest 批量按字段查询请求
type BatchGetByFieldRequest struct {
	// DocID 文档ID
	DocID string `json:"docid"`
	// SheetID 子表ID
	SheetID string `json:"sheet_id"`
	// FieldName 字段名
	FieldName string `json:"field_name"`
	// Values 字段值列表
	Values []string `json:"values"`
}

// BatchGetByFieldResponse 批量按字段查询响应
type BatchGetByFieldResponse[T model.BusinessModel] struct {
	// Records 记录列表
	Records []T `json:"records"`
}

// RecordService 泛型记录服务接口：T 为业务模型（需实现BusinessModel）
type RecordService[T model.BusinessModel] interface {
	// GetRecords 泛型查询：返回泛型切片、总条数、错误
	GetRecords(ctx context.Context, req *GetRecordsRequest) (*GetRecordsResponse[T], error)

	// CreateRecords 泛型创建：接收泛型切片，返回平台记录ID切片
	CreateRecords(ctx context.Context, req *CreateRecordsRequest[T]) (*CreateRecordsResponse, error)

	// UpdateRecords 泛型更新：支持按ID更新任意业务模型字段
	UpdateRecords(ctx context.Context, req *UpdateRecordsRequest[T], options ...RecordOptions) error

	// DeleteRecords 泛型删除：支持按业务模型的RecordID删除
	DeleteRecords(ctx context.Context, req *DeleteRecordsRequest) error
}

// RecordOption 记录操作选项类型
// type RecordOption func(*RecordOptions)

// RecordOptions 记录操作选项
type RecordOptions struct {
	PageSize         int
	PageNum          int
	Filter           string
	ViewID           string
	ZeroUpdateFields []string // 零值字段更新
}
