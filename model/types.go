package model

import (
	"time"
)

// Record 通用记录类型
type Record struct {
	RecordID    string                 `json:"record_id"`    // 记录ID
	CreateTime  time.Time              `json:"create_time"`  // 创建时间
	UpdateTime  time.Time              `json:"update_time"`  // 更新时间
	Values      map[string]interface{} `json:"values"`       // 单元格值
	CreatorName string                 `json:"creator_name"` // 创建者姓名
	UpdaterName string                 `json:"updater_name"` // 更新者姓名
}

// Field 通用字段类型
type Field struct {
	FieldID      string        `json:"field_id"`      // 字段ID
	FieldName    string        `json:"field_name"`    // 字段名称
	FieldType    FieldType     `json:"field_type"`    // 字段类型
	Options      []FieldOption `json:"options"`       // 字段选项（如单选、多选）
	Required     bool          `json:"required"`      // 是否必填
	DefaultValue interface{}   `json:"default_value"` // 默认值
}

// FieldType 字段类型
type FieldType string

const (
	FieldTypeText     FieldType = "text"     // 文本
	FieldTypeNumber   FieldType = "number"   // 数字
	FieldTypeDate     FieldType = "date"     // 日期时间
	FieldTypeSingle   FieldType = "single"   // 单选
	FieldTypeMulti    FieldType = "multi"    // 多选
	FieldTypeFile     FieldType = "file"     // 附件
	FieldTypeImage    FieldType = "image"    // 图片
	FieldTypePerson   FieldType = "person"   // 人员
	FieldTypeCheckbox FieldType = "checkbox" // 复选框
	FieldTypeURL      FieldType = "url"      // 链接
	FieldTypeFormula  FieldType = "formula"  // 公式
)

// FieldOption 字段选项
type FieldOption struct {
	OptionID   string `json:"option_id"`   // 选项ID
	OptionName string `json:"option_name"` // 选项名称
	Color      string `json:"color"`       // 选项颜色
}

// Sort 排序条件
type Sort struct {
	FieldName string `json:"field_name"` // 排序字段名称
	Desc      bool   `json:"desc"`       // 是否降序
}

// Filter 筛选条件
type Filter struct {
	FieldName string      `json:"field_name"` // 筛选字段名称
	Operator  FilterOp    `json:"operator"`   // 运算符
	Value     interface{} `json:"value"`      // 筛选值
}

// FilterOp 筛选运算符
type FilterOp string

const (
	FilterOpEq          FilterOp = "eq"           // 等于
	FilterOpNeq         FilterOp = "neq"          // 不等于
	FilterOpGt          FilterOp = "gt"           // 大于
	FilterOpLt          FilterOp = "lt"           // 小于
	FilterOpGte         FilterOp = "gte"          // 大于等于
	FilterOpLte         FilterOp = "lte"          // 小于等于
	FilterOpContains    FilterOp = "contains"     // 包含
	FilterOpNotContains FilterOp = "not_contains" // 不包含
	FilterOpIn          FilterOp = "in"           // 包含在
	FilterOpNotIn       FilterOp = "not_in"       // 不包含在
)

// TableInfo 表格信息
type TableInfo struct {
	DocID      string    `json:"doc_id"`      // 文档ID
	SheetID    string    `json:"sheet_id"`    // 表格ID
	SheetName  string    `json:"sheet_name"`  // 表格名称
	CreateTime time.Time `json:"create_time"` // 创建时间
	UpdateTime time.Time `json:"update_time"` // 更新时间
	Fields     []Field   `json:"fields"`      // 字段列表
}

// CellValue 单元格值
type CellValue struct {
	Type  string      `json:"type"`  // 值类型
	Value interface{} `json:"value"` // 值内容
}

// TextValue 文本值
type TextValue struct {
	Text string `json:"text"` // 文本内容
}

// NumberValue 数字值
type NumberValue struct {
	Value float64 `json:"value"` // 数字值
}

// DateValue 日期值
type DateValue struct {
	Value time.Time `json:"value"` // 日期值
}

// SingleValue 单选值
type SingleValue struct {
	OptionID string `json:"option_id"` // 选项ID
}

// MultiValue 多选值
type MultiValue struct {
	OptionIDs []string `json:"option_ids"` // 选项ID列表
}

// PersonValue 人员值
type PersonValue struct {
	UserID string `json:"user_id"` // 用户ID
}

// ImageValue 图片值
type ImageValue struct {
	ID     string `json:"id,omitempty"` // 图片ID，默认为文件名称
	URL    string `json:"url"`          // 图片URL
	Width  int32  `json:"width"`        // 图片宽度
	Height int32  `json:"height"`       // 图片高度
}

// FileValue 文件值
type FileValue struct {
	ID    string `json:"id"`    // 文件ID，唯一标识
	Title string `json:"title"` // 文件标题
	URL   string `json:"url"`   // 文件URL
	Name  string `json:"name"`  // 文件名
	Size  int64  `json:"size"`  // 文件大小
}
