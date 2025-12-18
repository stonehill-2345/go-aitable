package core

// Platform 平台类型，用于标识不同的AI表格平台
//
// 目前支持的平台包括：企微智能表、飞书多维表格、钉钉AI表格
//
// 用法示例:
//
//	client, err := aitable.NewClient(ctx, aitable.WithPlatform(aitable.PlatformWeCom))
type Platform string

// 平台类型常量定义
const (
	PlatformWeCom    Platform = "wecom"
	PlatformFeishu   Platform = "feishu"
	PlatformDingTalk Platform = "dingtalk"
)

// FieldType 字段类型，用于标识表格中的字段类型
//
// 支持多种字段类型，包括文本、数字、日期时间、单选、多选等
//
// 用法示例:
//
//	// 定义一个带有字段类型标签的业务模型
//	// type Product struct {
//	//     Name     string `json:"name" aitabledb:"type:text"`
//	//     Price    float64 `json:"price" aitabledb:"type:number"`
//	// }
type FieldType string

// 字段类型常量定义
const (
	FieldTypeText     FieldType = "text"
	FieldTypeNumber   FieldType = "number"
	FieldTypeDate     FieldType = "date"
	FieldTypeSingle   FieldType = "single"
	FieldTypeMulti    FieldType = "multi"
	FieldTypeFile     FieldType = "file"
	FieldTypeImage    FieldType = "image"
	FieldTypePerson   FieldType = "person"
	FieldTypeCheckbox FieldType = "checkbox"
	FieldTypeURL      FieldType = "url"
	FieldTypeFormula  FieldType = "formula"
)

// ImageValue 图片值，用于表示图片类型字段的值
//
// 包含图片的URL、宽高信息，以及可选的ID
//
// 用法示例:
//
//	// 定义包含图片字段的业务模型
//	// type User struct {
//	//     Avatar []core.ImageValue `json:"avatar"`
//	// }
//
//	// 使用图片字段
//	// user := &User{
//	//     Avatar: []core.ImageValue{{URL: "https://example.com/avatar.jpg", Width: 100, Height: 100}},
//	// }
type ImageValue struct {
	ID     string `json:"id,omitempty"`    // 图片ID，默认为文件名称，可选
	Title  string `json:"title,omitempty"` // 图片标题，可选
	URL    string `json:"url"`             // 图片URL，必填
	Width  int32  `json:"width"`           // 图片宽度，必填
	Height int32  `json:"height"`          // 图片高度，必填
}

// URLValue URL值，用于表示URL类型字段的值
//
// 包含URL地址和可选的标题
//
// 用法示例:
//
//	// 定义包含URL字段的业务模型
//	// type Article struct {
//	//     Link []core.URLValue `json:"link"`
//	// }
//
//	// 使用URL字段
//	// article := &Article{
//	//     Link: []core.URLValue{{Title: "文章链接", URL: "https://example.com/article"}},
//	// }
type URLValue struct {
	Title string `json:"title,omitempty"` // URL标题，可选
	URL   string `json:"url"`             // URL地址，必填
}

// BusinessModel 基础业务模型约束，所有业务结构体必须实现该接口
//
// 业务模型是连接统一API和具体业务逻辑的桥梁，每个业务结构体都需要实现该接口
//
// 用法示例:
//
//	// 定义业务模型
//	// type Product struct {
//	//     RecordID string  `json:"record_id"`
//	//     Name     string  `json:"name"`
//	//     Price    float64 `json:"price"`
//	// }
//
//	// 实现BusinessModel接口
//	// func (p *Product) GetRecordID() string { return p.RecordID }
//	// func (p *Product) SetRecordID(id string) { p.RecordID = id }
//	// func (p *Product) IsBusinessModel() {}
type BusinessModel interface {
	// GetRecordID 获取记录ID，各平台表格行ID的统一抽象
	GetRecordID() string
	// SetRecordID 设置记录ID，平台返回ID后反向赋值
	SetRecordID(id string)
	// IsBusinessModel 空方法，仅用于约束结构体类型
	IsBusinessModel()
}

// BusinessModelSlice 泛型切片约束，用于批量操作
//
// 支持任意基于BusinessModel的切片类型，用于批量操作记录
//
// 用法示例:
//
//	// 定义批量创建请求
//	// type BatchCreateRequest[T core.BusinessModel] struct {
//	//     Records core.BusinessModelSlice[T] `json:"records"`
//	// }
//
//	// 使用批量请求
//	// req := &BatchCreateRequest[Product]{
//	//     Records: []Product{{Name: "产品1"}, {Name: "产品2"}},
//	// }
type BusinessModelSlice[T BusinessModel] interface {
	~[]T // 支持任意基于T的切片类型
}
