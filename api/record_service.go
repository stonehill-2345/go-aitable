package api

import (
	"context"

	"github.com/stonehill-2345/aitable-sdk/model"
)

// RecordService 泛型记录服务接口：T 为业务模型（需实现BusinessModel）
type RecordService[T model.BusinessModel] interface {
	// GetRecords 泛型查询：返回泛型切片、总条数、错误
	GetRecords(ctx context.Context, tableID string, opts ...RecordOption) ([]T, int64, error)

	// CreateRecords 泛型创建：接收泛型切片，返回平台记录ID切片
	CreateRecords(ctx context.Context, tableID string, records []T) ([]string, error)

	// UpdateRecords 泛型更新：支持按ID更新任意业务模型字段
	UpdateRecords(ctx context.Context, tableID string, records []T) error

	// DeleteRecords 泛型删除：支持按业务模型的RecordID删除
	DeleteRecords(ctx context.Context, tableID string, records []T) error

	// BatchGetByField 泛型批量查询：按自定义字段筛选（泛型筛选器）
	BatchGetByField(ctx context.Context, tableID string, fieldName string, values []string) ([]T, error)
}

// RecordOption 记录操作选项类型
type RecordOption func(*RecordOptions)

// RecordOptions 记录操作选项
type RecordOptions struct {
	PageSize int
	PageNum  int
	SortBy   string
	SortDesc bool
	Filter   string
	ViewID   string
	Fields   []string
}
