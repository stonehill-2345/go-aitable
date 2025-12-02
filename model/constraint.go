package model

// BusinessModel 基础业务模型约束：所有业务结构体必须实现该接口
type BusinessModel interface {
	// GetRecordID 获取记录ID（各平台表格行ID的统一抽象）
	GetRecordID() string
	// SetRecordID 设置记录ID（平台返回ID后反向赋值）
	SetRecordID(id string)
	// IsBusinessModel 空方法，仅用于约束结构体类型
	IsBusinessModel()
}

// BusinessModelSlice 泛型切片约束：用于批量操作
type BusinessModelSlice[T BusinessModel] interface {
	~[]T // 支持任意基于T的切片类型
}

// FieldMappableModel 表格字段映射约束：支持标签解析的业务模型（可选，增强字段映射能力）
type FieldMappableModel interface {
	BusinessModel
	// GetFieldTags 获取字段标签映射（name/type/sort等）
	GetFieldTags() map[string]map[string]string
}
