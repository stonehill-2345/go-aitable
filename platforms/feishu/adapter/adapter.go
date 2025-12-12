package adapter

import (
	"context"

	"github.com/stonehill-2345/go-aitable/core"
	"github.com/stonehill-2345/go-aitable/core/api"
	"github.com/stonehill-2345/go-aitable/core/option"
	"github.com/stonehill-2345/go-aitable/platforms/feishu"
)

// init 注册飞书适配器。当前为占位实现，后续补齐实际 API 调用。
func init() {
	api.RegisterPlatform(core.PlatformFeishu, NewFeiShuAdapter)
}

// FeiShuAdapter 飞书适配器骨架
type FeiShuAdapter struct {
	client *feishu.Client
}

// NewFeiShuAdapter 创建飞书适配器
func NewFeiShuAdapter(ctx context.Context, config any) (api.PlatformAdapter, error) {
	feiShuConfig, ok := config.(*option.FeiShuConfig)
	if !ok {
		return nil, core.NewError(core.ErrCodeInvalidParams, "invalid feishu config")
	}

	client, err := feishu.NewClient(*feiShuConfig)
	if err != nil {
		return nil, err
	}

	return &FeiShuAdapter{
		client: client,
	}, nil
}

// GetTableService 获取表格服务
func (a *FeiShuAdapter) GetTableService() (api.TableService, error) {
	return feishu.NewTableAdapter(a.client), nil
}

// GetRecordService 获取记录服务
func (a *FeiShuAdapter) GetRecordService() (api.RecordService[core.BusinessModel], error) {
	return feishu.NewRecordAdapter(a.client), nil
}

