package adapter

import (
	"context"

	"github.com/stonehill-2345/go-aitable/core"
	"github.com/stonehill-2345/go-aitable/core/api"
	"github.com/stonehill-2345/go-aitable/core/option"
	"github.com/stonehill-2345/go-aitable/platforms/wecom"
)

// 注册企微适配器
func init() {
	api.RegisterPlatform(core.PlatformWeCom, NewWeComAdapter)
}

// WeComAdapter 企微适配器
type WeComAdapter struct {
	client *wecom.Client
}

// NewWeComAdapter 创建企微适配器
func NewWeComAdapter(ctx context.Context, config any) (api.PlatformAdapter, error) {
	wecomConfig, ok := config.(*option.WeComConfig)
	if !ok {
		return nil, core.NewError(core.ErrCodeInvalidParams, "invalid wecom config")
	}

	client, err := wecom.NewClient(*wecomConfig)
	if err != nil {
		return nil, err
	}

	return &WeComAdapter{
		client: client,
	}, nil
}

// GetTableService 获取表格服务
func (a *WeComAdapter) GetTableService() (api.TableService, error) {
	return NewTableAdapter(a.client), nil
}

// GetRecordService 获取记录服务
func (a *WeComAdapter) GetRecordService() (api.RecordService[core.BusinessModel], error) {
	return NewRecordAdapter(a.client), nil
}

// GetClient 获取企微客户端实例
func (a *WeComAdapter) GetClient() *wecom.Client {
	return a.client
}
