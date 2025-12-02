package generic

import (
	"reflect"

	"github.com/stonehill-2345/aitable-sdk/model"
)

// FilterFields 泛型字段筛选：基于业务结构体标签筛选字段
// model: 业务模型实例
// filterFunc: 筛选函数，接收标签值，返回是否保留该字段
// 返回筛选后的字段映射（字段名 → 字段值）
func FilterFields[T model.BusinessModel](model T, filterFunc func(tag string) bool) map[string]interface{} {
	result := make(map[string]interface{})

	v := reflect.ValueOf(model).Elem()
	t := reflect.TypeOf(model).Elem()

	// 遍历所有字段
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		fieldValue := v.Field(i)

		// 获取name标签
		nameTag := field.Tag.Get("name")
		if nameTag == "" {
			// 如果没有name标签，使用JSON标签或字段名
			jsonTag := field.Tag.Get("json")
			if jsonTag != "" {
				nameTag = jsonTag
			} else {
				nameTag = field.Name
			}
		}

		// 应用筛选函数
		if filterFunc(nameTag) {
			// 只有可导出字段才能被访问
			if fieldValue.CanInterface() {
				result[nameTag] = fieldValue.Interface()
			}
		}
	}

	return result
}
