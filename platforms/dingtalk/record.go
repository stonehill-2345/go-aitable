package dingtalk

import (
	"context"

	"github.com/stonehill-2345/go-aitable/core"
	"github.com/stonehill-2345/go-aitable/core/api"
	"github.com/stonehill-2345/go-aitable/core/option"
)

// RecordAdapter 钉钉记录服务骨架
type RecordAdapter[T core.BusinessModel] struct {
	client *Client
}

// NewRecordAdapter 创建泛型记录服务
func NewRecordAdapter(client *Client) api.RecordService[core.BusinessModel] {
	return &RecordAdapter[core.BusinessModel]{client: client}
}

// GetRecords 占位
func (a *RecordAdapter[T]) GetRecords(ctx context.Context, _ *api.GetRecordsRequest) (*api.GetRecordsResponse[T], error) {
	return nil, core.NewError(core.ErrCodePlatformNotSupported, "dingtalk records not implemented")
}

// CreateRecords 占位
func (a *RecordAdapter[T]) CreateRecords(ctx context.Context, _ *api.CreateRecordsRequest[T]) (*api.CreateRecordsResponse, error) {
	return nil, core.NewError(core.ErrCodePlatformNotSupported, "dingtalk create records not implemented")
}

// UpdateRecords 占位
func (a *RecordAdapter[T]) UpdateRecords(ctx context.Context, _ *api.UpdateRecordsRequest[T], _ ...option.RecordOptions) error {
	return core.NewError(core.ErrCodePlatformNotSupported, "dingtalk update records not implemented")
}

// DeleteRecords 占位
func (a *RecordAdapter[T]) DeleteRecords(ctx context.Context, _ *api.DeleteRecordsRequest) error {
	return core.NewError(core.ErrCodePlatformNotSupported, "dingtalk delete records not implemented")
}

