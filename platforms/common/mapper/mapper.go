package mapper

// FieldMapper 字段映射接口，定义业务模型与平台字段之间的转换规则
type FieldMapper interface {
	// ToPlatform 将业务模型转换为平台特定的字段值映射
	// model: 业务模型实例
	// returns: 平台特定的字段值映射，key为平台字段名，value为平台字段值
	// error: 转换过程中的错误
	ToPlatform(model any) (map[string]any, error)

	// FromPlatform 将平台特定的字段值映射转换为业务模型
	// values: 平台特定的字段值映射，key为平台字段名，value为平台字段值
	// target: 目标业务模型实例（指针）
	// error: 转换过程中的错误
	FromPlatform(values map[string]any, target any) error
}
