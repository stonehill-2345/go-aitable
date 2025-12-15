package adapter

import (
	"context"

	"github.com/stonehill-2345/go-aitable/core"
	"github.com/stonehill-2345/go-aitable/core/api"
	"github.com/stonehill-2345/go-aitable/core/option"
	"github.com/stonehill-2345/go-aitable/platforms/wecom"
)

// RecordAdapter 泛型企微记录服务适配器
type RecordAdapter[T core.BusinessModel] struct {
	client   *wecom.Client
	fieldMap map[string]string
}

// NewRecordAdapter 创建企微记录服务适配器
func NewRecordAdapter(client *wecom.Client) api.RecordService[core.BusinessModel] {
	// 默认字段映射
	fieldMap := make(map[string]string)

	return &RecordAdapter[core.BusinessModel]{
		client:   client,
		fieldMap: fieldMap,
	}
}

// GetGenericRecordAdapter 创建泛型企微记录服务适配器
func GetGenericRecordAdapter[T core.BusinessModel](client *wecom.Client) api.RecordService[T] {
	// 默认字段映射
	fieldMap := make(map[string]string)

	return &RecordAdapter[T]{
		client:   client,
		fieldMap: fieldMap,
	}
}

// GetRecords 获取记录列表
func (a *RecordAdapter[T]) GetRecords(ctx context.Context, req *api.GetRecordsRequest) (*api.GetRecordsResponse[T], error) {
	// 处理选项
	options := &option.RecordOptions{}
	if req.Options != nil {
		options = req.Options
	}

	// 构建企微请求
	wecomReq := &wecom.GetRecordsRequest{
		DocID:   req.DocID,
		SheetID: req.SheetID,
		ViewID:  options.ViewID,
		Offset:  (options.PageNum - 1) * options.PageSize,
		Limit:   options.PageSize,
		Sort:    wecom.BuildSorts(new(T)),
	}

	// 调用企微API
	resp, err := a.client.GetRecords(ctx, wecomReq)
	if err != nil {
		return nil, err
	}

	// 转换为业务模型
	businessRecords := make([]T, 0, len(resp.Records))
	for _, record := range resp.Records {
		business := wecom.ParseTableRecord[T](record.Values)
		// 设置记录ID
		business.SetRecordID(record.RecordID)
		businessRecords = append(businessRecords, business)
	}

	return &api.GetRecordsResponse[T]{
		Records: businessRecords,
		Total:   int64(resp.Total),
	}, nil
}

// CreateRecords 创建记录
func (a *RecordAdapter[T]) CreateRecords(ctx context.Context, req *api.CreateRecordsRequest[T]) (*api.CreateRecordsResponse, error) {
	// 转换为企微请求
	wecomRecords := make([]struct {
		Values map[string]any `json:"values"`
	}, 0, len(req.Records))

	// 使用 BuildTableRecord 构建动态值
	for _, businessRecord := range req.Records {
		// 直接使用业务模型构建动态记录
		values := wecom.BuildTableRecord(businessRecord)
		wecomRecords = append(wecomRecords, struct {
			Values map[string]any `json:"values"`
		}{
			Values: values,
		})
	}

	// 构建请求
	wecomReq := &wecom.AddRecordsRequest{
		DocID:   req.DocID,
		SheetID: req.SheetID,
		Records: wecomRecords,
	}

	// 调用企微API
	resp, err := a.client.AddRecords(ctx, wecomReq)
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
func (a *RecordAdapter[T]) UpdateRecords(ctx context.Context, req *api.UpdateRecordsRequest[T], options ...option.RecordOptions) error {
	// 转换为企微请求
	wecomRecords := make([]struct {
		RecordID string         `json:"record_id"`
		Values   map[string]any `json:"values"`
	}, 0, len(req.Records))

	// 使用 BuildTableRecord 构建动态更新值
	for _, businessRecord := range req.Records {
		// 获取记录ID
		recordID := businessRecord.GetRecordID()
		values := wecom.BuildTableRecord(businessRecord, options...)
		wecomRecords = append(wecomRecords, struct {
			RecordID string         `json:"record_id"`
			Values   map[string]any `json:"values"`
		}{
			RecordID: recordID,
			Values:   values,
		})
	}

	// 构建请求
	wecomReq := &wecom.UpdateRecordsRequest{
		DocID:   req.DocID,
		SheetID: req.SheetID,
		Records: wecomRecords,
	}

	// 调用企微API
	_, err := a.client.UpdateRecords(ctx, wecomReq)
	return err
}

// DeleteRecords 删除记录
func (a *RecordAdapter[T]) DeleteRecords(ctx context.Context, req *api.DeleteRecordsRequest) error {
	// 提取记录ID
	recordIDs := req.RecordIDs

	// 构建请求
	wecomReq := &wecom.DeleteRecordsRequest{
		DocID:     req.DocID,
		SheetID:   req.SheetID,
		RecordIDs: recordIDs,
	}

	// 调用企微API
	_, err := a.client.DeleteRecords(ctx, wecomReq)
	return err
}
