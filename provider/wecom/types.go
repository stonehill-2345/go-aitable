package wecom

import (
	"time"
)

// 定义自定义类型作为context键，避免键冲突
type contextKey string

// AccessTokenExpiredKey 用于标识token过期的context键
const AccessTokenExpiredKey = contextKey("access_token_expired")

// KeyType常量定义
const (
	// KeyTypeFieldTitle 使用字段标题作为键类型
	KeyTypeFieldTitle = "CELL_VALUE_KEY_TYPE_FIELD_TITLE"
	// KeyTypeFieldID 使用字段ID作为键类型
	KeyTypeFieldID = "CELL_VALUE_KEY_TYPE_FIELD_ID"
)

// WeComRecord 企微记录模型，实现BusinessModel接口
type WeComRecord struct {
	RecordID   string                 `json:"record_id"`
	Values     map[string]interface{} `json:"values"`
	CreateTime time.Time              `json:"create_time"`
	UpdateTime time.Time              `json:"update_time"`
}

// TokenResponse 授权Token响应结构体
type TokenResponse struct {
	Code    int    `json:"code"`    // 200 表示OK
	Message string `json:"message"` // 描述信息
	Data    string `json:"data"`    // 授权token
}

type GetAccessTokenResponse struct {
	ErrorCode    int    `json:"errcode"`
	ErrorMessage string `json:"errmsg"`
	AccessToken  string `json:"access_token"`
	ExpiresIn    int    `json:"expires_in"`
}

// Sort 排序字段
type Sort struct {
	FieldTitle string `json:"field_title"` // 排序字段标题，必填
	Desc       bool   `json:"desc"`        // 是否进行降序排序，默认值为 false
}

// Record 记录信息
type Record struct {
	RecordID    string         `json:"record_id"`    // 记录ID
	CreateTime  string         `json:"create_time"`  // 创建时间
	UpdateTime  string         `json:"update_time"`  // 更新时间
	Values      map[string]any `json:"values"`       // 单元格值
	CreatorName string         `json:"creator_name"` // 创建者姓名
	UpdaterName string         `json:"updater_name"` // 更新者姓名
}

// CellTextValue 单元格值
type CellTextValue struct {
	Type string `json:"type,omitempty"` // 类型，内容为文本(值为text)、内容为链接(值为url)，非必填
	Text string `json:"text"`           // 文本内容，非必填
	Link string `json:"link"`           // 链接，当type时url时，表示链接跳转url，非必填
}

// CellImageValue 单元格值
type CellImageValue struct {
	ID       string `json:"id,omitempty"`        // 图片 ID,自定义id
	Title    string `json:"title,omitempty"`     // 图片标题
	ImageUrl string `json:"image_url,omitempty"` // 图片链接，通过上传图片接口获取
	Width    int32  `json:"width,omitempty"`     // 图片宽度
	Height   int32  `json:"height,omitempty"`    // 图片高度
}

// CellOptionValue 选项值
type CellOptionValue struct {
	ID    string `json:"id,omitempty"`    // 选项ID
	Style int    `json:"style,omitempty"` // 样式
	Text  string `json:"text,omitempty"`  // 选项文本
}

// GetRecordsRequest 查询记录请求参数
type GetRecordsRequest struct {
	DocID   string `json:"docid"`    // 文档ID，必填
	SheetID string `json:"sheet_id"` // 表格ID，必填
	ViewID  string `json:"view_id"`  // 视图ID，必填 （注意使用一个不存在同步所有人配置视图ID，否则会返回非全量数据）
	Offset  int    `json:"offset"`   // 偏移量，必填
	Limit   int    `json:"limit"`    // 每页数量，必填
	Sort    []Sort `json:"sort"`     // 排序字段，非必填
}

// GetRecordsResponse 查询记录响应数据
type GetRecordsResponse struct {
	ErrCode int      `json:"errcode"`  // 错误码，0表示成功
	ErrMsg  string   `json:"errmsg"`   // 错误信息
	Total   int      `json:"total"`    // 总记录数
	HasMore bool     `json:"has_more"` // 是否还有更多记录
	Next    int      `json:"next"`     // 下一次查询的偏移量
	Records []Record `json:"records"`  // 记录列表
}

// AddRecordsRequest 新增记录请求参数
type AddRecordsRequest struct {
	DocID   string `json:"docid"`    // 文档ID，必填
	SheetID string `json:"sheet_id"` // 表格ID，必填
	KeyType string `json:"key_type"` // 键类型，必填，使用 KeyTypeFieldTitle（key用字段标题表示）或 KeyTypeFieldID（key用字段ID表示）
	Records []struct {
		Values map[string]any `json:"values"` // 单元格值，必填
	} `json:"records"` // 记录列表，必填
}

// AddRecordsResponse 新增记录响应数据
type AddRecordsResponse struct {
	ErrCode int    `json:"errcode"` // 错误码，0表示成功
	ErrMsg  string `json:"errmsg"`  // 错误信息
	Records []struct {
		RecordID string `json:"record_id"` // 新增的记录ID
	} `json:"records"` // 新增的记录列表
}

// UpdateRecordsRequest 更新记录请求参数
type UpdateRecordsRequest struct {
	DocID   string `json:"docid"`    // 文档ID，必填
	SheetID string `json:"sheet_id"` // 表格ID，必填
	KeyType string `json:"key_type"` // 键类型，必填，使用 KeyTypeFieldTitle（key用字段标题表示）或 KeyTypeFieldID（key用字段ID表示）
	Records []struct {
		RecordID string         `json:"record_id"` // 记录ID，必填
		Values   map[string]any `json:"values"`    // 单元格值，必填
	} `json:"records"` // 记录列表，必填
}

// UpdateRecordsResponse 更新记录响应数据
type UpdateRecordsResponse struct {
	ErrCode int    `json:"errcode"` // 错误码，0表示成功
	ErrMsg  string `json:"errmsg"`  // 错误信息
}

// DeleteRecordsRequest 删除记录请求参数
type DeleteRecordsRequest struct {
	DocID     string   `json:"docid"`      // 文档ID，必填
	SheetID   string   `json:"sheet_id"`   // 表格ID，必填
	RecordIDs []string `json:"record_ids"` // 记录ID列表，必填
}

// DeleteRecordsResponse 删除记录响应数据
type DeleteRecordsResponse struct {
	ErrCode int    `json:"errcode"` // 错误码，0表示成功
	ErrMsg  string `json:"errmsg"`  // 错误信息
}

// GetDocBaseInfoResponse 获取文档基础信息响应
type GetDocBaseInfoResponse struct {
	ErrCode     int    `json:"errcode"` // 错误码，0表示成功
	ErrMsg      string `json:"errmsg"`  // 错误信息
	DocBaseInfo struct {
		DocID      string `json:"docid"`       // 文档ID
		DocName    string `json:"doc_name"`    // 文档名称
		CreateTime int64  `json:"create_time"` // 创建时间
		ModifyTime int64  `json:"modify_time"` // 修改时间
		DocType    int    `json:"doc_type"`    // 文档类型
	} `json:"doc_base_info"` // 文档基础信息
}

// UploadDocImageRequest 上传文档图片请求参数
type UploadDocImageRequest struct {
	DocID         string `json:"docid"`          // 文档ID，必填
	Base64Content string `json:"base64_content"` // base64编码的图片内容，必填
}

// UploadDocImageResponse 上传文档图片响应数据
type UploadDocImageResponse struct {
	ErrCode int    `json:"errcode"` // 错误码，0表示成功
	ErrMsg  string `json:"errmsg"`  // 错误信息
	URL     string `json:"url"`     // 图片URL
	Height  int    `json:"height"`  // 图片高度
	Width   int    `json:"width"`   // 图片宽度
	Size    int    `json:"size"`    // 图片大小，单位字节
}

// CreateDocRequest 创建文档请求参数
type CreateDocRequest struct {
	SpaceID    string   `json:"spaceid,omitempty"`     // 空间spaceid
	FatherID   string   `json:"fatherid,omitempty"`    // 父目录fileid
	DocType    uint32   `json:"doc_type"`              // 文档类型, 3:文档 4:表格 10:智能表格
	DocName    string   `json:"doc_name"`              // 文档名字
	AdminUsers []string `json:"admin_users,omitempty"` // 文档管理员userid
}

// CreateDocResponse 创建文档响应数据
type CreateDocResponse struct {
	ErrCode int    `json:"errcode"` // 错误码，0表示成功
	ErrMsg  string `json:"errmsg"`  // 错误信息
	URL     string `json:"url"`     // 新建文档的访问链接
	DocID   string `json:"docid"`   // 新建文档的docid
}

// GetSheetRequest 查询子表请求参数
type GetSheetRequest struct {
	DocID            string `json:"docid"`               // 文档ID
	SheetID          string `json:"sheet_id,omitempty"`  // 指定子表ID查询
	NeedAllTypeSheet bool   `json:"need_all_type_sheet"` // 是否获取所有类型子表
}

// GetSheetResponse 查询子表响应数据
type GetSheetResponse struct {
	ErrCode   int         `json:"errcode"`    // 错误码，0表示成功
	ErrMsg    string      `json:"errmsg"`     // 错误信息
	SheetList []SheetInfo `json:"sheet_list"` // 子表列表
}

// SheetInfo 子表信息
type SheetInfo struct {
	SheetID   string `json:"sheet_id"`   // 子表ID
	Title     string `json:"title"`      // 子表名称
	IsVisible bool   `json:"is_visible"` // 子表是否可见
	Type      string `json:"type"`       // 子表类型
}
