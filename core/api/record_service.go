package api

import (
	"context"

	"github.com/stonehill-2345/go-aitable/core"
	"github.com/stonehill-2345/go-aitable/core/option"
)

// GetRecordsRequest 查询记录请求，用于获取表格中的记录
//
// 用法示例:
//
//	// req := &api.GetRecordsRequest{
//	//     DocID:   "doc_123",
//	//     SheetID: "sheet_456",
//	//     Options: &option.RecordOptions{
//	//         PageNum:  1,
//	//         PageSize: 10,
//	//     },
//	// }
type GetRecordsRequest struct {
	// DocID 文档ID，必填
	DocID string `json:"docid"`
	// SheetID 子表ID，必填
	SheetID string `json:"sheet_id"`
	// Options 查询选项，可选
	Options *option.RecordOptions `json:"options,omitempty"`
}

// GetRecordsResponse 查询记录响应，包含记录列表和总条数
//
// 用法示例:
//
//	// resp, err := recordService.GetRecords(ctx, req)
//	// if err != nil {
//	//     log.Fatal(err)
//	// }
//	// fmt.Printf("获取到 %d 条记录，共 %d 条\n", len(resp.Records), resp.Total)
type GetRecordsResponse[T core.BusinessModel] struct {
	// Records 记录列表
	Records []T `json:"records"`
	// Total 总记录数
	Total int64 `json:"total"`
}

// CreateRecordsRequest 创建记录请求，用于向表格中添加新记录
//
// 用法示例:
//
//	// req := &api.CreateRecordsRequest[Product]{
//	//     DocID:   "doc_123",
//	//     SheetID: "sheet_456",
//	//     Records: []Product{
//	//         {
//	//             Name:  "产品1",
//	//             Price: 100.0,
//	//         },
//	//     },
//	// }
type CreateRecordsRequest[T core.BusinessModel] struct {
	// DocID 文档ID，必填
	DocID string `json:"docid"`
	// SheetID 子表ID，必填
	SheetID string `json:"sheet_id"`
	// Records 要创建的记录列表，必填
	Records []T `json:"records"`
}

// CreateRecordsResponse 创建记录响应，包含创建的记录ID列表
//
// 用法示例:
//
//	// resp, err := recordService.CreateRecords(ctx, req)
//	// if err != nil {
//	//     log.Fatal(err)
//	// }
//	// fmt.Printf("创建成功，记录ID：%v\n", resp.RecordIDs)
type CreateRecordsResponse struct {
	// RecordIDs 创建的记录ID列表
	RecordIDs []string `json:"record_ids"`
}

// UpdateRecordsRequest 更新记录请求，用于更新表格中的记录
//
// 用法示例:
//
//	// req := &api.UpdateRecordsRequest[Product]{
//	//     DocID:   "doc_123",
//	//     SheetID: "sheet_456",
//	//     Records: []Product{
//	//         {
//	//             RecordID: "record_789",
//	//             Name:     "更新后的产品",
//	//             Price:    150.0,
//	//         },
//	//     },
//	// }
type UpdateRecordsRequest[T core.BusinessModel] struct {
	// DocID 文档ID，必填
	DocID string `json:"docid"`
	// SheetID 子表ID，必填
	SheetID string `json:"sheet_id"`
	// Records 要更新的记录列表，必填
	Records []T `json:"records"`
}

// DeleteRecordsRequest 删除记录请求，用于删除表格中的记录
//
// 用法示例:
//
//	// req := &api.DeleteRecordsRequest{
//	//     DocID:     "doc_123",
//	//     SheetID:   "sheet_456",
//	//     RecordIDs: []string{"record_789", "record_012"},
//	// }
type DeleteRecordsRequest struct {
	// DocID 文档ID，必填
	DocID string `json:"docid"`
	// SheetID 子表ID，必填
	SheetID string `json:"sheet_id"`
	// RecordIDs 要删除的记录ID列表，必填
	RecordIDs []string `json:"record_ids"`
}

// BatchGetByFieldRequest 批量按字段查询请求，用于根据字段值批量查询记录
//
// 用法示例:
//
//	// req := &api.BatchGetByFieldRequest{
//	//     DocID:     "doc_123",
//	//     SheetID:   "sheet_456",
//	//     FieldName: "name",
//	//     Values:    []string{"产品1", "产品2"},
//	// }
type BatchGetByFieldRequest struct {
	// DocID 文档ID，必填
	DocID string `json:"docid"`
	// SheetID 子表ID，必填
	SheetID string `json:"sheet_id"`
	// FieldName 字段名，必填
	FieldName string `json:"field_name"`
	// Values 字段值列表，必填
	Values []string `json:"values"`
}

// BatchGetByFieldResponse 批量按字段查询响应，包含匹配的记录列表
//
// 用法示例:
//
//	// resp, err := recordService.BatchGetByField(ctx, req)
//	// if err != nil {
//	//     log.Fatal(err)
//	// }
//	// fmt.Printf("匹配到 %d 条记录\n", len(resp.Records))
type BatchGetByFieldResponse[T core.BusinessModel] struct {
	// Records 记录列表
	Records []T `json:"records"`
}

// RecordService 泛型记录服务接口，提供记录的增删改查操作
//
// 泛型参数 T 为业务模型，必须实现 core.BusinessModel 接口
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
//	// 获取泛型记录服务
//	// client, err := api.NewClient(ctx, opts...)
//	// if err != nil {
//	//     log.Fatal(err)
//	// }
//	// recordService, err := api.GetGenericRecordServiceFromClient[Product](client)
//	// if err != nil {
//	//     log.Fatal(err)
//	// }
type RecordService[T core.BusinessModel] interface {
	// GetRecords 查询记录，返回泛型切片、总条数和错误
	GetRecords(ctx context.Context, req *GetRecordsRequest) (*GetRecordsResponse[T], error)

	// CreateRecords 创建记录，接收泛型切片，返回平台记录ID切片
	CreateRecords(ctx context.Context, req *CreateRecordsRequest[T]) (*CreateRecordsResponse, error)

	// UpdateRecords 更新记录，支持按ID更新任意业务模型字段
	UpdateRecords(ctx context.Context, req *UpdateRecordsRequest[T], options ...option.RecordOptions) error

	// DeleteRecords 删除记录，支持按业务模型的RecordID删除
	DeleteRecords(ctx context.Context, req *DeleteRecordsRequest) error
}
