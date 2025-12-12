package wecom

import (
	"context"

	"github.com/stonehill-2345/go-aitable/core"
)

// RecordServiceImpl 泛型记录服务实现
type RecordServiceImpl[T core.BusinessModel] struct {
	client   *Client
	fieldMap map[string]string
}

// NewRecordService 创建泛型记录服务实例
func NewRecordService[T core.BusinessModel](client *Client) core.RecordService[T] {
	// 默认字段映射
	fieldMap := make(map[string]string)

	return &RecordServiceImpl[T]{
		client:   client,
		fieldMap: fieldMap,
	}
}

// GetRecords 获取记录列表
func (s *RecordServiceImpl[T]) GetRecords(ctx context.Context, req *core.GetRecordsRequest) (*core.GetRecordsResponse[T], error) {
	// 处理选项
	options := &core.RecordOptions{}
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
		Sort:    BuildSorts(new(T)),
	}

	// 调用企微API
	resp, err := s.client.GetRecords(ctx, wecomReq)
	if err != nil {
		return nil, err
	}

	// 转换为业务模型
	businessRecords := make([]T, 0, len(resp.Records))
	for _, record := range resp.Records {
		business := ParseTableRecord[T](record.Values)
		businessRecords = append(businessRecords, business)
	}

	return &core.GetRecordsResponse[T]{
		Records: businessRecords,
		Total:   int64(resp.Total),
	}, nil
}

// CreateRecords 创建记录
func (s *RecordServiceImpl[T]) CreateRecords(ctx context.Context, req *core.CreateRecordsRequest[T]) (*core.CreateRecordsResponse, error) {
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

	return &core.CreateRecordsResponse{
		RecordIDs: recordIDs,
	}, nil
}

// UpdateRecords 更新记录
func (s *RecordServiceImpl[T]) UpdateRecords(ctx context.Context, req *core.UpdateRecordsRequest[T], options ...core.RecordOptions) error {
	// 转换为企微请求
	wecomRecords := make([]struct {
		RecordID string         `json:"record_id"`
		Values   map[string]any `json:"values"`
	}, 0, len(req.Records))

	// 使用 CompareTableRecord 构建动态更新值
	for _, businessRecord := range req.Records {
		// 获取记录ID
		recordID := businessRecord.GetRecordID()
		values := BuildTableRecord(businessRecord, options...)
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
func (s *RecordServiceImpl[T]) DeleteRecords(ctx context.Context, req *core.DeleteRecordsRequest) error {
	// 提取记录ID
	recordIDs := req.RecordIDs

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
