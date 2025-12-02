package generic

import (
	"reflect"
	"sort"
	"strconv"
	"strings"

	"github.com/stonehill-2345/aitable-sdk/model"
)

// SortRecords 泛型排序：基于业务结构体的sort标签排序
// records: 要排序的记录切片
// 返回排序后的记录切片和可能的错误
func SortRecords[T model.BusinessModel](records []T) ([]T, error) {
	if len(records) == 0 {
		return records, nil
	}

	// 解析排序规则
	sortFields, err := parseSortTags[T](records[0])
	if err != nil {
		return records, err
	}

	// 如果没有排序规则，直接返回
	if len(sortFields) == 0 {
		return records, nil
	}

	// 排序记录
	sort.SliceStable(records, func(i, j int) bool {
		for _, sortField := range sortFields {
			// 获取字段值
			vi := reflect.ValueOf(records[i]).Elem().FieldByName(sortField.FieldName)
			vj := reflect.ValueOf(records[j]).Elem().FieldByName(sortField.FieldName)

			// 比较字段值
			result := compareValues(vi, vj, sortField.Desc)
			if result != 0 {
				return result < 0
			}
		}
		return false
	})

	return records, nil
}

// sortField 排序字段规则
type sortField struct {
	Order     int    // 排序顺序（1, 2, 3...）
	FieldName string // 字段名
	Desc      bool   // 是否降序
}

// parseSortTags 解析结构体的sort标签，返回排序规则
func parseSortTags[T model.BusinessModel](model T) ([]sortField, error) {
	var sortFields []sortField

	t := reflect.TypeOf(model).Elem()

	// 遍历所有字段
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		sortTag := field.Tag.Get("sort")
		if sortTag == "" {
			continue
		}

		// 解析sort标签，格式：idx1_desc_true
		parts := strings.Split(sortTag, "_")
		if len(parts) != 3 {
			continue
		}

		// 解析排序顺序
		orderStr := strings.TrimPrefix(parts[0], "idx")
		order, err := strconv.Atoi(orderStr)
		if err != nil {
			continue
		}

		// 解析排序方向
		desc := parts[1] == "desc"

		// 解析是否启用排序
		enabled, err := strconv.ParseBool(parts[2])
		if err != nil || !enabled {
			continue
		}

		// 添加到排序规则
		sortFields = append(sortFields, sortField{
			Order:     order,
			FieldName: field.Name,
			Desc:      desc,
		})
	}

	// 按排序顺序排序
	sort.SliceStable(sortFields, func(i, j int) bool {
		return sortFields[i].Order < sortFields[j].Order
	})

	return sortFields, nil
}

// compareValues 比较两个反射值
// 返回：
//
//	-1 if a < b
//	 0 if a == b
//	 1 if a > b
//
// 如果是降序，结果会反转
func compareValues(a, b reflect.Value, desc bool) int {
	// 确保值可以比较
	if !a.CanInterface() || !b.CanInterface() {
		return 0
	}

	// 获取实际值
	av := a.Interface()
	bv := b.Interface()

	var result int

	// 根据类型进行比较
	switch a.Kind() {
	case reflect.String:
		as := av.(string)
		bs := bv.(string)
		result = strings.Compare(as, bs)

	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		ai := a.Int()
		bi := b.Int()
		if ai < bi {
			result = -1
		} else if ai > bi {
			result = 1
		}

	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		au := a.Uint()
		bu := b.Uint()
		if au < bu {
			result = -1
		} else if au > bu {
			result = 1
		}

	case reflect.Float32, reflect.Float64:
		af := a.Float()
		bf := b.Float()
		if af < bf {
			result = -1
		} else if af > bf {
			result = 1
		}

	default:
		// 不支持的类型，返回0
		return 0
	}

	// 如果是降序，反转结果
	if desc {
		result = -result
	}

	return result
}
