package wecom

import (
	"context"
	"time"

	"github.com/stonehill-2345/go-aitable/api"
	"github.com/stonehill-2345/go-aitable/generic"
	"github.com/stonehill-2345/go-aitable/model"
)

// RecordServiceImpl 泛型记录服务实现
type RecordServiceImpl[T model.BusinessModel] struct {
	client    *Client
	converter *generic.GenericConverter[*model.StandardRecord, WeComRecord, T]
	fieldMap  map[string]string
}

// NewRecordService 创建泛型记录服务实例
func NewRecordService[T model.BusinessModel](client *Client) api.RecordService[T] {
	// 默认字段映射
	fieldMap := make(map[string]string)

	return &RecordServiceImpl[T]{
		client:    client,
		converter: generic.NewGenericConverter[*model.StandardRecord, WeComRecord, T](fieldMap),
		fieldMap:  fieldMap,
	}
}

// GetRecords 获取记录列表
func (s *RecordServiceImpl[T]) GetRecords(ctx context.Context, req *api.GetRecordsRequest) (*api.GetRecordsResponse[T], error) {
	// 处理选项
	options := &api.RecordOptions{}
	if req.Options != nil {
		options = req.Options
	}

	// 构建企微请求
	wecomReq := &GetRecordsRequest{
		DocID:   req.DocID,
		SheetID: req.SheetID,
		ViewID:  options.ViewID,
		Offset:  (options.PageNum - 1) * options.PageSize,
		Limit:   options.PageSize,
	}

	// 调用企微API
	resp, err := s.client.GetRecords(ctx, wecomReq)
	if err != nil {
		return nil, err
	}

	// 转换为标准模型
	standardRecords := make([]*model.StandardRecord, 0, len(resp.Records))
	for _, record := range resp.Records {
		// 转换企微记录到标准记录
		standardRecord, err := s.convertWeComRecordToStandard(record)
		if err != nil {
			return nil, err
		}
		standardRecords = append(standardRecords, &standardRecord)
	}

	// 转换为业务模型
	businessRecords := make([]T, 0, len(standardRecords))
	for _, standard := range standardRecords {
		business, err := s.converter.StandardToBusiness(standard)
		if err != nil {
			return nil, err
		}
		businessRecords = append(businessRecords, business)
	}

	return &api.GetRecordsResponse[T]{
		Records: businessRecords,
		Total:   int64(resp.Total),
	}, nil
}

// CreateRecords 创建记录
func (s *RecordServiceImpl[T]) CreateRecords(ctx context.Context, req *api.CreateRecordsRequest[T]) (*api.CreateRecordsResponse, error) {
	// 转换为企微请求
	wecomRecords := make([]struct {
		Values map[string]any `json:"values"`
	}, 0, len(req.Records))

	// 使用 BuildTableRecord 构建动态值
	for _, businessRecord := range req.Records {
		// 直接使用业务模型构建动态记录
		values := BuildTableRecord(businessRecord)
		wecomRecords = append(wecomRecords, struct {
			Values map[string]any `json:"values"`
		}{
			Values: values,
		})
	}

	// 构建请求
	wecomReq := &AddRecordsRequest{
		DocID:   req.DocID,
		SheetID: req.SheetID,
		Records: wecomRecords,
	}

	// 调用企微API
	resp, err := s.client.AddRecords(ctx, wecomReq)
	if err != nil {
		return nil, err
	}

	// 提取记录ID
	recordIDs := make([]string, 0, len(resp.Records))
	for _, record := range resp.Records {
		recordIDs = append(recordIDs, record.RecordID)
	}

	return &api.CreateRecordsResponse{
		RecordIDs: recordIDs,
	}, nil
}

// UpdateRecords 更新记录
func (s *RecordServiceImpl[T]) UpdateRecords(ctx context.Context, req *api.UpdateRecordsRequest[T]) error {
	// 转换为企微请求
	wecomRecords := make([]struct {
		RecordID string         `json:"record_id"`
		Values   map[string]any `json:"values"`
	}, 0, len(req.Records))

	// 使用 CompareTableRecord 构建动态更新值
	for _, businessRecord := range req.Records {
		// 获取记录ID
		standardRecord, err := s.converter.BusinessToStandard(businessRecord)
		if err != nil {
			return err
		}
		recordID := standardRecord.GetRecordID()

		// 构建更新值
		values := BuildTableRecord(businessRecord)
		wecomRecords = append(wecomRecords, struct {
			RecordID string         `json:"record_id"`
			Values   map[string]any `json:"values"`
		}{
			RecordID: recordID,
			Values:   values,
		})
	}

	// 构建请求
	wecomReq := &UpdateRecordsRequest{
		DocID:   req.DocID,
		SheetID: req.SheetID,
		Records: wecomRecords,
	}

	// 调用企微API
	_, err := s.client.UpdateRecords(ctx, wecomReq)
	return err
}

// DeleteRecords 删除记录
func (s *RecordServiceImpl[T]) DeleteRecords(ctx context.Context, req *api.DeleteRecordsRequest[T]) error {
	// 提取记录ID
	recordIDs := make([]string, 0, len(req.Records))
	for _, record := range req.Records {
		recordIDs = append(recordIDs, record.GetRecordID())
	}

	// 构建请求
	wecomReq := &DeleteRecordsRequest{
		DocID:     req.DocID,
		SheetID:   req.SheetID,
		RecordIDs: recordIDs,
	}

	// 调用企微API
	_, err := s.client.DeleteRecords(ctx, wecomReq)
	return err
}

// convertWeComRecordToStandard 转换企微记录到标准记录
func (s *RecordServiceImpl[T]) convertWeComRecordToStandard(record Record) (model.StandardRecord, error) {
	// 解析时间
	createTime, _ := time.Parse(time.RFC3339, record.CreateTime)
	updateTime, _ := time.Parse(time.RFC3339, record.UpdateTime)

	// 处理值，将复杂结构转换为简单格式
	values := make(map[string]interface{})
	for field, value := range record.Values {
		processedValue := s.processCellValue(value)
		values[field] = processedValue
	}

	return model.StandardRecord{
		RecordID:   record.RecordID,
		Values:     values,
		CreateTime: createTime,
		UpdateTime: updateTime,
	}, nil
}

// processCellValue 处理单元格值，保留原始结构以便后续解析
func (s *RecordServiceImpl[T]) processCellValue(value interface{}) interface{} {
	// 对于所有类型，暂时保留原始结构
	// 因为泛型转换器需要原始结构来正确解析不同类型的字段
	return value
}

// GetRecordID 获取记录ID
func (r WeComRecord) GetRecordID() string {
	return r.RecordID
}

// SetRecordID 设置记录ID
func (r WeComRecord) SetRecordID(id string) {
	r.RecordID = id
}

// IsBusinessModel 空方法，仅用于约束
func (r WeComRecord) IsBusinessModel() {}
