package adapter

import (
	"context"

	"github.com/stonehill-2345/go-aitable/core"
	"github.com/stonehill-2345/go-aitable/core/api"
	"github.com/stonehill-2345/go-aitable/core/option"
	"github.com/stonehill-2345/go-aitable/platforms/dingtalk"
)

// init 注册钉钉适配器。当前为占位实现，后续补齐实际 API 调用。
func init() {
	api.RegisterPlatform(core.PlatformDingTalk, NewDingTalkAdapter)
}

// DingTalkAdapter 钉钉适配器骨架
type DingTalkAdapter struct {
	client *dingtalk.Client
}

// NewDingTalkAdapter 创建钉钉适配器
func NewDingTalkAdapter(ctx context.Context, config any) (api.PlatformAdapter, error) {
	dingTalkConfig, ok := config.(*option.DingTalkConfig)
	if !ok {
		return nil, core.NewError(core.ErrCodeInvalidParams, "invalid dingtalk config")
	}

	client, err := dingtalk.NewClient(*dingTalkConfig)
	if err != nil {
		return nil, err
	}

	return &DingTalkAdapter{
		client: client,
	}, nil
}

// GetTableService 获取表格服务
func (a *DingTalkAdapter) GetTableService() (api.TableService, error) {
	return dingtalk.NewTableAdapter(a.client), nil
}

// GetRecordService 获取记录服务
func (a *DingTalkAdapter) GetRecordService() (api.RecordService[core.BusinessModel], error) {
	return dingtalk.NewRecordAdapter(a.client), nil
}

