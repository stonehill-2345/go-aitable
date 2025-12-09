package api

// AITableClient 泛型客户端接口：T 为平台配置类型（如 WeComConfig/DingTalkConfig/FeiShuConfig）
type AITableClient[T any] interface {
	// GetConfig 泛型配置获取：返回平台特有配置
	GetConfig() T
}
