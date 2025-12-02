package api

import (
	"github.com/stonehill-2345/aitable-sdk/model"
)

// ModelConverter 泛型模型转换器接口：S为标准模型，P为平台模型，T为业务模型
type ModelConverter[S, P, T model.BusinessModel] interface {
	// BusinessToStandard 业务模型 → 标准模型
	BusinessToStandard(T) (S, error)

	// StandardToPlatform 标准模型 → 平台模型
	StandardToPlatform(S) (P, error)

	// PlatformToStandard 平台模型 → 标准模型
	PlatformToStandard(P) (S, error)

	// StandardToBusiness 标准模型 → 业务模型
	StandardToBusiness(S) (T, error)
}
