package generic

import (
	"fmt"
	"reflect"

	"github.com/stonehill-2345/aitable-sdk/model"
)

// GenericConverter 通用泛型转换器实现
type GenericConverter[S, P, T model.BusinessModel] struct {
	// FieldMap 字段映射规则：业务字段 → 平台字段
	FieldMap map[string]string
	// PlatformFieldMap 平台字段 → 业务字段映射（反向映射）
	PlatformFieldMap map[string]string
}

// NewGenericConverter 创建泛型转换器实例
func NewGenericConverter[S, P, T model.BusinessModel](fieldMap map[string]string) *GenericConverter[S, P, T] {
	// 自动生成反向映射
	platformFieldMap := make(map[string]string)
	for k, v := range fieldMap {
		platformFieldMap[v] = k
	}

	return &GenericConverter[S, P, T]{
		FieldMap:         fieldMap,
		PlatformFieldMap: platformFieldMap,
	}
}

// BusinessToStandard 业务模型 → 标准模型
func (c *GenericConverter[S, P, T]) BusinessToStandard(business T) (S, error) {
	standard := new(S)
	stdVal := reflect.ValueOf(standard).Elem()
	bizVal := reflect.ValueOf(business).Elem()
	bizType := reflect.TypeOf(business).Elem()

	// 初始化Values映射
	values := make(map[string]interface{})

	// 遍历业务模型字段
	for i := 0; i < bizType.NumField(); i++ {
		field := bizType.Field(i)
		fieldName := field.Name
		fieldValue := bizVal.Field(i)

		// 从标签获取映射的字段名
		nameTag := field.Tag.Get("name")
		if nameTag == "" {
			// 如果没有name标签，使用JSON标签或字段名
			jsonTag := field.Tag.Get("json")
			if jsonTag != "" {
				nameTag = jsonTag
			} else {
				nameTag = fieldName
			}
		}

		// 将字段值添加到Values映射
		values[nameTag] = fieldValue.Interface()
	}

	// 设置StandardRecord字段
	stdVal.FieldByName("RecordID").SetString(business.GetRecordID())
	stdVal.FieldByName("Values").Set(reflect.ValueOf(values))

	return *standard, nil
}

// StandardToPlatform 标准模型 → 平台模型
func (c *GenericConverter[S, P, T]) StandardToPlatform(standard S) (P, error) {
	platform := new(P)

	// 这里需要平台特定的转换逻辑
	// 实际实现时需要根据不同平台模型的结构进行转换

	return *platform, nil
}

// PlatformToStandard 平台模型 → 标准模型
func (c *GenericConverter[S, P, T]) PlatformToStandard(platform P) (S, error) {
	standard := new(S)

	// 这里需要平台特定的转换逻辑
	// 实际实现时需要根据不同平台模型的结构进行转换

	return *standard, nil
}

// StandardToBusiness 标准模型 → 业务模型
func (c *GenericConverter[S, P, T]) StandardToBusiness(standard S) (T, error) {
	business := new(T)
	bizVal := reflect.ValueOf(business).Elem()
	stdVal := reflect.ValueOf(standard).Elem()
	bizType := reflect.TypeOf(business).Elem()

	// 获取标准模型的Values映射
	values := stdVal.FieldByName("Values").Interface().(map[string]interface{})

	// 遍历业务模型字段
	for i := 0; i < bizType.NumField(); i++ {
		field := bizType.Field(i)
		fieldName := field.Name
		fieldValue := bizVal.Field(i)

		// 从标签获取映射的字段名
		nameTag := field.Tag.Get("name")
		if nameTag == "" {
			// 如果没有name标签，使用JSON标签或字段名
			jsonTag := field.Tag.Get("json")
			if jsonTag != "" {
				nameTag = jsonTag
			} else {
				nameTag = fieldName
			}
		}

		// 从Values映射中获取对应的值并设置到业务模型
		if val, ok := values[nameTag]; ok && fieldValue.CanSet() {
			valType := reflect.TypeOf(val)
			fieldType := field.Type

			// 类型转换
			if valType.ConvertibleTo(fieldType) {
				fieldValue.Set(reflect.ValueOf(val).Convert(fieldType))
			}
		}
	}

	// 设置RecordID
	// 使用反射调用SetRecordID方法
	recordID := standard.GetRecordID()
	reflect.ValueOf(business).MethodByName("SetRecordID").Call([]reflect.Value{reflect.ValueOf(recordID)})

	return *business, nil
}

// BatchConvert 泛型批量转换（复用单条转换逻辑）
func BatchConvert[F, R any](from []F, convertFunc func(F) (R, error)) ([]R, error) {
	result := make([]R, 0, len(from))

	for _, item := range from {
		converted, err := convertFunc(item)
		if err != nil {
			return nil, fmt.Errorf("batch convert failed: %w", err)
		}
		result = append(result, converted)
	}

	return result, nil
}

// 泛型转换器实现了 api.ModelConverter 接口
// 注：泛型类型的接口实现检查会在运行时根据具体类型参数确定，无需编译时检查
