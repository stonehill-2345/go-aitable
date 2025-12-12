package api

import (
	"context"

	"github.com/stonehill-2345/go-aitable/core"
)

// PlatformAdapter 平台适配器接口
type PlatformAdapter interface {
	// GetTableService 获取表格服务
	GetTableService() (TableService, error)
	// GetRecordService 获取记录服务
	GetRecordService() (RecordService[core.BusinessModel], error)
}

// AdapterCreator 适配器工厂函数类型
type AdapterCreator func(ctx context.Context, config any) (PlatformAdapter, error)

// PlatformRegistry 平台注册表
type PlatformRegistry struct {
	adapters map[core.Platform]AdapterCreator
}

// NewPlatformRegistry 创建新的平台注册表
func NewPlatformRegistry() *PlatformRegistry {
	return &PlatformRegistry{
		adapters: make(map[core.Platform]AdapterCreator),
	}
}

// Register 注册平台适配器
func (r *PlatformRegistry) Register(platform core.Platform, creator AdapterCreator) {
	r.adapters[platform] = creator
}

// GetCreator 获取平台适配器工厂
func (r *PlatformRegistry) GetCreator(platform core.Platform) (AdapterCreator, bool) {
	creator, ok := r.adapters[platform]
	return creator, ok
}

// GetAllPlatforms 获取所有已注册平台
func (r *PlatformRegistry) GetAllPlatforms() []core.Platform {
	platforms := make([]core.Platform, 0, len(r.adapters))
	for p := range r.adapters {
		platforms = append(platforms, p)
	}
	return platforms
}
