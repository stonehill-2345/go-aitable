package core

// Platform 平台类型
type Platform string

const (
	// PlatformWeCom 企微智能表
	PlatformWeCom Platform = "wecom"
	// PlatformFeishu 飞书多维表格
	PlatformFeishu Platform = "feishu"
	// PlatformDingTalk 钉钉AI表格
	PlatformDingTalk Platform = "dingtalk"
)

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

// ImageValue 图片值
type ImageValue struct {
	ID     string `json:"id,omitempty"` // 图片ID，默认为文件名称
	URL    string `json:"url"`          // 图片URL
	Width  int32  `json:"width"`        // 图片宽度
	Height int32  `json:"height"`       // 图片高度
}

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
