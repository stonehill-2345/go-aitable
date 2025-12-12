package mapper

import (
	"errors"
	"reflect"
	"strings"
)

// TagFieldMapper 基于标签的字段映射器，支持通过结构体标签进行字段映射
type TagFieldMapper struct {
	// tagName 用于映射的标签名称
	tagName string
}

// NewTagFieldMapper 创建一个新的基于标签的字段映射器
// tagName: 用于映射的标签名称，例如 "wecom", "feishu", "dingtalk"
func NewTagFieldMapper(tagName string) *TagFieldMapper {
	return &TagFieldMapper{
		tagName: tagName,
	}
}

// ToPlatform 将业务模型转换为平台特定的字段值映射
func (m *TagFieldMapper) ToPlatform(model any) (map[string]any, error) {
	if model == nil {
		return nil, errors.New("model cannot be nil")
	}

	// 获取模型的反射值
	modelValue := reflect.ValueOf(model)
	modelType := modelValue.Type()

	// 处理指针类型
	if modelType.Kind() == reflect.Ptr {
		modelValue = modelValue.Elem()
		modelType = modelValue.Type()
	}

	// 检查是否为结构体类型
	if modelType.Kind() != reflect.Struct {
		return nil, errors.New("model must be a struct or a pointer to a struct")
	}

	result := make(map[string]any)

	// 遍历结构体的所有字段
	for i := 0; i < modelType.NumField(); i++ {
		field := modelType.Field(i)
		fieldValue := modelValue.Field(i)

		// 检查字段是否可导出
		if !field.IsExported() {
			continue
		}

		// 获取标签值
		tagValue := field.Tag.Get(m.tagName)
		if tagValue == "" || tagValue == "-" {
			continue
		}

		// 解析标签：平台字段名,可选配置
		// 例如：`wecom:"field_name,option1,option2"`
		tagParts := strings.Split(tagValue, ",")
		platformFieldName := tagParts[0]

		// 获取字段的实际值
		var actualValue any
		if fieldValue.Kind() == reflect.Ptr {
			if fieldValue.IsNil() {
				continue
			}
			actualValue = fieldValue.Elem().Interface()
		} else {
			actualValue = fieldValue.Interface()
		}

		result[platformFieldName] = actualValue
	}

	return result, nil
}

// FromPlatform 将平台特定的字段值映射转换为业务模型
func (m *TagFieldMapper) FromPlatform(values map[string]any, target any) error {
	if target == nil {
		return errors.New("target cannot be nil")
	}

	// 获取目标的反射值
	targetValue := reflect.ValueOf(target)
	if targetValue.Kind() != reflect.Ptr {
		return errors.New("target must be a pointer to a struct")
	}

	targetValue = targetValue.Elem()
	targetType := targetValue.Type()

	// 检查是否为结构体类型
	if targetType.Kind() != reflect.Struct {
		return errors.New("target must be a pointer to a struct")
	}

	// 遍历结构体的所有字段
	for i := 0; i < targetType.NumField(); i++ {
		field := targetType.Field(i)
		fieldValue := targetValue.Field(i)

		// 检查字段是否可导出
		if !field.IsExported() {
			continue
		}

		// 获取标签值
		tagValue := field.Tag.Get(m.tagName)
		if tagValue == "" || tagValue == "-" {
			continue
		}

		// 解析标签：平台字段名,可选配置
		tagParts := strings.Split(tagValue, ",")
		platformFieldName := tagParts[0]

		// 检查平台字段值是否存在
		platformValue, ok := values[platformFieldName]
		if !ok {
			continue
		}

		// 将平台值转换为目标字段类型
		if err := m.convertValue(platformValue, fieldValue); err != nil {
			return err
		}
	}

	return nil
}

// convertValue 将平台值转换为目标字段类型
func (m *TagFieldMapper) convertValue(platformValue any, targetField reflect.Value) error {
	// 如果目标字段是指针类型
	if targetField.Kind() == reflect.Ptr {
		// 如果平台值为nil，直接跳过
		if platformValue == nil {
			return nil
		}

		// 创建指针指向的类型实例
		fieldType := targetField.Type().Elem()
		newValue := reflect.New(fieldType)
		targetField.Set(newValue)
		targetField = newValue.Elem()
	}

	// 获取平台值的类型和目标字段的类型
	platformValueType := reflect.TypeOf(platformValue)
	targetFieldType := targetField.Type()

	// 如果类型相同，直接赋值
	if platformValueType == targetFieldType {
		targetField.Set(reflect.ValueOf(platformValue))
		return nil
	}

	// 处理基本类型转换
	platformValueReflect := reflect.ValueOf(platformValue)
	if platformValueReflect.Type().ConvertibleTo(targetFieldType) {
		targetField.Set(platformValueReflect.Convert(targetFieldType))
		return nil
	}

	return errors.New("unsupported type conversion")
}
