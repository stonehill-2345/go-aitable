package api

import (
	"context"

	"github.com/stonehill-2345/go-aitable/core"
)

// PlatformAdapter 平台适配器接口，定义了平台适配器需要实现的方法
//
// 平台适配器是连接统一API和具体平台实现的桥梁，每个支持的平台都需要实现该接口
//
// 用法示例:
//
//	// 实现企微适配器
//	// type WeComAdapter struct {
//	//     client *wecom.Client
//	// }
//
//	// func (a *WeComAdapter) GetTableService() (TableService, error) {
//	//     return NewTableAdapter(a.client), nil
//	// }
//
//	// func (a *WeComAdapter) GetRecordService() (RecordService[core.BusinessModel], error) {
//	//     return NewRecordAdapter(a.client), nil
//	// }
type PlatformAdapter interface {
	// GetTableService 获取表格服务实例，用于表格相关操作
	GetTableService() (TableService, error)

	// GetRecordService 获取记录服务实例，用于记录相关操作
	GetRecordService() (RecordService[core.BusinessModel], error)
}

// AdapterCreator 适配器工厂函数类型，用于创建平台适配器实例
//
// 参数:
//
//	ctx - 上下文
//	config - 平台配置
//
// 返回:
//
//	PlatformAdapter - 平台适配器实例
//	err - 错误信息
//
// 用法示例:
//
//	// 定义企微适配器工厂
//	// func NewWeComAdapter(ctx context.Context, config any) (api.PlatformAdapter, error) {
//	//     // 实现适配器创建逻辑
//	// }
type AdapterCreator func(ctx context.Context, config any) (PlatformAdapter, error)

// PlatformRegistry 平台注册表，用于管理和注册不同平台的适配器工厂
//
// 平台注册表是SDK的核心组件之一，负责维护平台类型与适配器工厂的映射关系
//
// 用法示例:
//
//	// 创建平台注册表
//	// registry := api.NewPlatformRegistry()
//
//	// 注册企微适配器
//	// registry.Register(core.PlatformWeCom, NewWeComAdapter)
type PlatformRegistry struct {
	adapters map[core.Platform]AdapterCreator
}

// NewPlatformRegistry 创建新的平台注册表实例
//
// 返回:
//
//	*PlatformRegistry - 平台注册表实例
//
// 用法示例:
//
//	// registry := api.NewPlatformRegistry()
func NewPlatformRegistry() *PlatformRegistry {
	return &PlatformRegistry{
		adapters: make(map[core.Platform]AdapterCreator),
	}
}

// Register 注册平台适配器工厂
//
// 参数:
//
//	platform - 平台类型
//	creator - 适配器工厂函数
//
// 用法示例:
//
//	// registry.Register(core.PlatformWeCom, NewWeComAdapter)
func (r *PlatformRegistry) Register(platform core.Platform, creator AdapterCreator) {
	r.adapters[platform] = creator
}

// GetCreator 获取平台适配器工厂
//
// 参数:
//
//	platform - 平台类型
//
// 返回:
//
//	AdapterCreator - 适配器工厂函数
//	bool - 是否找到对应的适配器工厂
//
// 用法示例:
//
//	// creator, ok := registry.GetCreator(core.PlatformWeCom)
//	// if !ok {
//	//     // 处理平台不支持的情况
//	// }
func (r *PlatformRegistry) GetCreator(platform core.Platform) (AdapterCreator, bool) {
	creator, ok := r.adapters[platform]
	return creator, ok
}

// GetAllPlatforms 获取所有已注册的平台类型
//
// 返回:
//
//	[]core.Platform - 已注册的平台类型列表
//
// 用法示例:
//
//	// platforms := registry.GetAllPlatforms()
//	// fmt.Printf("支持的平台: %v\n", platforms)
func (r *PlatformRegistry) GetAllPlatforms() []core.Platform {
	platforms := make([]core.Platform, 0, len(r.adapters))
	for p := range r.adapters {
		platforms = append(platforms, p)
	}
	return platforms
}