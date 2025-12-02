package api

import (
	"context"
)

// TableService 表格管理服务接口
type TableService interface {
	// GetTableInfo 获取表格基本信息
	GetTableInfo(ctx context.Context, tableID string) (*TableInfo, error)

	// GetTableFields 获取表格字段列表
	GetTableFields(ctx context.Context, tableID string) ([]Field, error)
}

// TableInfo 表格基本信息
type TableInfo struct {
	TableID    string `json:"table_id"`    // 表格ID
	TableName  string `json:"table_name"`  // 表格名称
	DocID      string `json:"doc_id"`      // 文档ID（如果适用）
	CreateTime int64  `json:"create_time"` // 创建时间（时间戳）
	UpdateTime int64  `json:"update_time"` // 更新时间（时间戳）
	RowCount   int64  `json:"row_count"`   // 行数
}

// Field 表格字段信息
type Field struct {
	FieldID   string        `json:"field_id"`   // 字段ID
	FieldName string        `json:"field_name"` // 字段名称
	FieldType FieldType     `json:"field_type"` // 字段类型
	Options   []FieldOption `json:"options"`    // 字段选项（如单选、多选）
	Required  bool          `json:"required"`   // 是否必填
}

// FieldType 字段类型
type FieldType string

// FieldOption 字段选项
type FieldOption struct {
	OptionID   string `json:"option_id"`   // 选项ID
	OptionName string `json:"option_name"` // 选项名称
	Color      string `json:"color"`       // 选项颜色
}
