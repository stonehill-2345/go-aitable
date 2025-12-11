package wecom

import (
	"fmt"
	"net/url"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/stonehill-2345/go-aitable/model"
)

// ParseTableRecord 适用于V2版本，解析动态结构对比（map[string][]any）
func ParseTableRecord[T any](values map[string]any) T {
	var result T
	t := reflect.TypeOf(result)

	// 处理指针类型，获取实际的结构体类型
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}

	// 确保是结构体类型
	if t.Kind() != reflect.Struct {
		return result
	}

	// 获取 result 的 Value，处理指针类型
	resultValue := reflect.ValueOf(&result).Elem()
	for resultValue.Kind() == reflect.Pointer {
		if resultValue.IsNil() {
			// 如果指针为 nil，创建新实例
			resultValue.Set(reflect.New(resultValue.Type().Elem()))
		}
		resultValue = resultValue.Elem()
	}

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		fieldName := field.Tag.Get("name")
		cellType := field.Tag.Get("type")
		if fieldName == "" || cellType == "" {
			continue
		}
		// 非导出字段跳过（PkgPath 非空表示未导出）
		if field.PkgPath != "" {
			continue
		}
		for fieldKey, raw := range values {
			if fieldKey == fieldName {
				cell := ParseCell(raw)
				fieldValue := resultValue.FieldByName(field.Name)
				if !fieldValue.IsValid() {
					// 调试：字段无效
					fmt.Printf("字段无效: %s, 类型: %v\n", field.Name, resultValue.Type())
					continue
				}
				if !fieldValue.CanSet() {
					// 调试：字段不可设置
					fmt.Printf("字段不可设置: %s, 类型: %v\n", field.Name, fieldValue.Type())
					continue
				}
				switch cellType {
				case "text", "option":
					if len(cell.GetText()) > 0 {
						if fieldValue.Kind() == reflect.String {
							fieldValue.SetString(cell.GetText()[0])
						} else if fieldValue.Kind() == reflect.Slice && fieldValue.Type().Elem().Kind() == reflect.String {
							fieldValue.Set(reflect.ValueOf(cell.GetText()))
						}
					}
				case "number":
					if cell.GetFloat() != 0 {
						fieldValue.SetFloat(cell.GetFloat())
					}
				case "date":
					if !cell.GetTime().IsZero() {
						fieldValue.Set(reflect.ValueOf(cell.GetTime()))
					}
				case "url":
					if len(cell.GetUrl()) > 0 {
						if fieldValue.Kind() == reflect.Slice && fieldValue.Type().Elem().Kind() == reflect.Struct && fieldValue.Type().Elem().Name() == "CellTextValue" {
							fieldValue.Set(reflect.ValueOf(cell.GetUrl()))
						} else if fieldValue.Kind() == reflect.Struct && fieldValue.Type() == reflect.TypeOf(CellTextValue{}) {
							fieldValue.Set(reflect.ValueOf(cell.GetUrl()[0]))
						} else if fieldValue.Kind() == reflect.String {
							fieldValue.SetString(cell.GetUrl()[0].Text)
						}
					}
				case "image":
					if len(cell.GetImage()) > 0 {
						if fieldValue.Kind() == reflect.Slice && fieldValue.Type().Elem().Kind() == reflect.Struct && fieldValue.Type().Elem().Name() == "CellImageValue" {
							fieldValue.Set(reflect.ValueOf(cell.GetImage()))
						} else if fieldValue.Kind() == reflect.Struct && fieldValue.Type() == reflect.TypeOf(CellImageValue{}) {
							fieldValue.Set(reflect.ValueOf(cell.GetImage()[0]))
						} else if fieldValue.Kind() == reflect.String {
							fieldValue.SetString(cell.GetImage()[0].ImageUrl)
						} else if fieldValue.Kind() == reflect.Slice && fieldValue.Type().Elem().Kind() == reflect.Struct && fieldValue.Type().Elem().Name() == "ImageValue" && fieldValue.Type().Elem().PkgPath() == "github.com/stonehill-2345/go-aitable/model" {
							// 处理[]model.ImageValue类型
							imageValues := cell.GetImage()
							coreImageValues := make([]model.ImageValue, 0, len(imageValues))
							for _, img := range imageValues {
								coreImageValues = append(coreImageValues, model.ImageValue{
									ID:     img.ID,
									URL:    img.ImageUrl,
									Width:  img.Width,
									Height: img.Height,
								})
							}
							fieldValue.Set(reflect.ValueOf(coreImageValues))
						} else if fieldValue.Kind() == reflect.Struct && fieldValue.Type().Name() == "ImageValue" && fieldValue.Type().PkgPath() == "github.com/stonehill-2345/go-aitable/model" {
							// 处理单个model.ImageValue类型
							img := cell.GetImage()[0]
							coreImageValue := model.ImageValue{
								ID:     img.ID,
								URL:    img.ImageUrl,
								Width:  img.Width,
								Height: img.Height,
							}
							fieldValue.Set(reflect.ValueOf(coreImageValue))
						}
					}
				}
				break
			}
		}
	}
	return result
}

// BuildTableRecord 适用于V2版本，构建动态结构对比（map[string][]any）
func BuildTableRecord[T any](value T) map[string]any {
	result := make(map[string]any)

	v := reflect.ValueOf(value)
	t := reflect.TypeOf(value)
	// 解引用指针
	for v.Kind() == reflect.Pointer {
		if v.IsNil() {
			return result
		}
		v = v.Elem()
		t = v.Type()
	}
	// 仅处理结构体
	if v.Kind() != reflect.Struct {
		return result
	}

	for i := 0; i < t.NumField(); i++ {
		sf := t.Field(i)
		cellType := sf.Tag.Get("type")
		fieldName := sf.Tag.Get("name")
		sync := sf.Tag.Get("sync")
		// name和cellType不能为空
		if fieldName == "" || cellType == "" {
			continue
		}
		if sync == "false" {
			continue
		}
		// 非导出字段跳过（PkgPath 非空表示未导出）
		if sf.PkgPath != "" {
			continue
		}
		fv := v.Field(i)
		switch cellType {
		case "text", "option": // 兼容Option选项操作：若传入string类型，则转换为[]CellTextValue
			if fv.Kind() == reflect.Slice && fv.Type().Elem().Kind() == reflect.Struct && fv.Type().Elem().Name() == "CellTextValue" {
				if fv.Len() >= 0 { // 空切片不做处理
					result[fieldName] = fv.Interface()
				}
			} else if fv.Kind() == reflect.Slice && fv.Type().Elem().Kind() == reflect.String {
				strSlice := fv.Interface().([]string)
				textValues := make([]CellTextValue, 0, len(strSlice))
				for _, s := range strSlice {
					if s == "" { // 空字符串不做处理
						continue
					}
					textValues = append(textValues, CellTextValue{Text: s, Type: "text"})
				}
				if len(textValues) > 0 { // 空切片不做处理
					result[fieldName] = textValues
				}
			} else if fv.Kind() == reflect.String && fv.String() != "" { // 零值空字符串不做处理
				result[fieldName] = []CellTextValue{{Text: fv.String(), Type: "text"}}
			}
		case "number":
			if num, ok := toFloat64(fv); ok {
				result[fieldName] = num
			}
		case "date": // 智能表的数据日期，string(以毫秒为单位的unix时间戳)
			if tm, ok := toTime(fv); ok {
				if tm.IsZero() { // 零值时间不做处理
					continue
				}
				result[fieldName] = strconv.FormatInt(tm.UnixMilli(), 10)
			}
		case "url": // 兼容链接操作：若传入string类型，则转换为[]CellTextValue
			if fv.Kind() == reflect.Slice && fv.Type().Elem().Kind() == reflect.Struct && fv.Type().Elem().Name() == "CellTextValue" {
				if fv.Len() == 0 { // 空切片不做处理
					continue
				}
				result[fieldName] = fv.Interface()
			} else if fv.Kind() == reflect.Slice && fv.Type().Elem().Kind() == reflect.String {
				strSlice := fv.Interface().([]string)
				textValues := make([]CellTextValue, 0, len(strSlice))
				for _, s := range strSlice {
					if s == "" { // 空字符串不做处理
						continue
					}
					textValues = append(textValues, CellTextValue{Text: s, Type: "url", Link: s})
				}
				result[fieldName] = textValues
			} else if fv.Kind() == reflect.Struct && fv.Type() == reflect.TypeOf(CellTextValue{}) {
				if fv.Interface().(CellTextValue).Text == "" { // 零值空字符串不做处理
					continue
				}
				result[fieldName] = []CellTextValue{fv.Interface().(CellTextValue)}
			} else if fv.Kind() == reflect.String && fv.String() != "" { // 零值空字符串不做处理
				result[fieldName] = []CellTextValue{{Text: fv.String(), Type: "url", Link: fv.String()}}
			}
		case "image":
			// 兼容图片操作：若传入string类型，则转换为[]CellImageValue
			if fv.Kind() == reflect.Slice && fv.Type().Elem().Kind() == reflect.Struct && fv.Type().Elem().Name() == "CellImageValue" {
				if fv.Len() == 0 { // 空切片不做处理
					continue
				}
				result[fieldName] = fv.Interface()
			} else if fv.Kind() == reflect.Slice && fv.Type().Elem().Kind() == reflect.Struct && fv.Type().Elem().Name() == "ImageValue" {
				// 支持model.ImageValue切片类型
				if fv.Len() == 0 { // 空切片不做处理
					continue
				}
				// 转换为[]CellImageValue
				imageValues := make([]CellImageValue, 0, fv.Len())
				for j := 0; j < fv.Len(); j++ {
					elem := fv.Index(j)
					urlField := elem.FieldByName("URL")
					widthField := elem.FieldByName("Width")
					heightField := elem.FieldByName("Height")

					// 检查URL字段是否有效且非空
					if urlField.IsValid() && urlField.Kind() == reflect.String && urlField.String() != "" {
						cellImage := CellImageValue{
							ImageUrl: urlField.String(),
						}
						// 检查Width和Height字段是否有效
						if widthField.IsValid() && widthField.Kind() == reflect.Int32 {
							// 使用Int()方法获取值，然后转换为int32
							cellImage.Width = int32(widthField.Int())
						}
						if heightField.IsValid() && heightField.Kind() == reflect.Int32 {
							// 使用Int()方法获取值，然后转换为int32
							cellImage.Height = int32(heightField.Int())
						}
						imageValues = append(imageValues, cellImage)
					}
				}
				if len(imageValues) > 0 {
					result[fieldName] = imageValues
				}
			} else if fv.Kind() == reflect.Struct && fv.Type() == reflect.TypeOf(CellImageValue{}) {
				if fv.Interface().(CellImageValue).ImageUrl == "" { // 零值空字符串不做处理
					continue
				}
				result[fieldName] = []CellImageValue{fv.Interface().(CellImageValue)}
			} else if fv.Kind() == reflect.Struct && fv.Type().Elem().Name() == "ImageValue" {
				// 支持单个model.ImageValue类型
				// 修复：当fv.Kind()是reflect.Struct时，fv.Type()已经是具体的结构体类型，不需要再调用.Elem()
			} else if fv.Kind() == reflect.Struct && fv.Type() == reflect.TypeOf(model.ImageValue{}) {
				// 支持单个model.ImageValue类型
				urlField := fv.FieldByName("URL")
				if urlField.IsValid() && urlField.Kind() == reflect.String && urlField.String() != "" {
					cellImage := CellImageValue{
						ImageUrl: urlField.String(),
					}
					// 检查Width和Height字段是否有效
					widthField := fv.FieldByName("Width")
					heightField := fv.FieldByName("Height")
					if widthField.IsValid() && widthField.Kind() == reflect.Int32 {
						// 使用Int()方法获取值，然后转换为int32
						cellImage.Width = int32(widthField.Int())
					}
					if heightField.IsValid() && heightField.Kind() == reflect.Int32 {
						// 使用Int()方法获取值，然后转换为int32
						cellImage.Height = int32(heightField.Int())
					}
					result[fieldName] = []CellImageValue{cellImage}
				}
			} else if fv.Kind() == reflect.String && fv.String() != "" { // 零值空字符串不做处理
				result[fieldName] = []CellImageValue{{ImageUrl: fv.String()}}
			}
		default:
			continue
		}
	}
	return result
}

// CompareTableRecord 适用于V2版本，对比动态结构对比（map[string][]any）
func CompareTableRecord[T any](newData, tableData T) map[string]any {
	updateData := map[string]any{}

	// 处理 newData 反射信息
	nv := reflect.ValueOf(newData)
	nt := reflect.TypeOf(newData)
	for nv.Kind() == reflect.Pointer {
		if nv.IsNil() {
			return updateData
		}
		nv = nv.Elem()
		nt = nv.Type()
	}
	// 处理 tableData 反射信息
	ov := reflect.ValueOf(tableData)
	for ov.Kind() == reflect.Pointer {
		if ov.IsNil() {
			break
		}
		ov = ov.Elem()
	}
	if nv.Kind() != reflect.Struct || ov.Kind() != reflect.Struct {
		return updateData
	}

	// 字段逐个比较
	for i := 0; i < nt.NumField(); i++ {
		sf := nt.Field(i)
		sync := sf.Tag.Get("sync")
		cellType := sf.Tag.Get("type")
		fieldName := sf.Tag.Get("name")
		// name和cellType不能为空
		if fieldName == "" || cellType == "" {
			continue
		}
		if sync == "false" {
			continue
		}
		// 非导出字段跳过（PkgPath 非空表示未导出）
		if sf.PkgPath != "" {
			continue
		}
		nfv := nv.Field(i) // new value
		ofV := ov.Field(i) // old value

		switch cellType {
		case "text", "option":
			if nfv.Kind() == reflect.Slice && nfv.Type().Elem().Kind() == reflect.Struct && nfv.Type().Elem().Name() == "CellTextValue" {
				ns := nfv.Interface().([]CellTextValue)
				if os, ok := ofV.Interface().([]CellTextValue); ok {
					if len(ns) != len(os) {
						updateData[fieldName] = ns
					} else {
						for i := range ns {
							if ns[i].Text != os[i].Text || ns[i].Type != os[i].Type || ns[i].Link != os[i].Link {
								updateData[fieldName] = ns
								break
							}
						}
					}
				} else if len(ns) > 0 { // 空切片不做处理
					updateData[fieldName] = ns
				}
			} else if nfv.Kind() == reflect.Slice && nfv.Type().Elem().Kind() == reflect.String {
				ns := nfv.Interface().([]string)
				if os, ok := ofV.Interface().([]string); ok {
					if len(ns) != len(os) {
						newCell := []CellTextValue{}
						for _, s := range ns {
							if s == "" { // 空字符串不做处理
								continue
							}
							newCell = append(newCell, CellTextValue{Text: s, Type: "text"})
						}
						if len(newCell) > 0 { // 空切片不做处理
							updateData[fieldName] = newCell
						}
					} else {
						needUpdate := false
						for i := range ns {
							if ns[i] != os[i] {
								needUpdate = true
								break
							}
						}
						if needUpdate {
							newCell := []CellTextValue{}
							for _, s := range ns {
								if s == "" { // 空字符串不做处理
									continue
								}
								newCell = append(newCell, CellTextValue{Text: s, Type: "text"})
							}
							if len(newCell) > 0 { // 空切片不做处理
								updateData[fieldName] = newCell
							}
						}
					}
				} else if len(ns) > 0 { // 空切片不做处理
					newCell := []CellTextValue{}
					for _, s := range ns {
						if s == "" { // 空字符串不做处理
							continue
						}
						newCell = append(newCell, CellTextValue{Text: s, Type: "text"})
					}
					if len(newCell) > 0 { // 空切片不做处理
						updateData[fieldName] = newCell
					}
				}
			} else if nfv.Kind() == reflect.String && ofV.Kind() == reflect.String {
				ns, os := nfv.String(), ofV.String()
				if ns != os && ns != "" { // 零值空字符串不做处理
					updateData[fieldName] = []CellTextValue{{Text: ns, Type: "text"}}
				}
			}
		case "date":
			if ns, ok1 := toTime(nfv); ok1 {
				if os, ok2 := toTime(ofV); ok2 {
					if !ns.Equal(os) {
						updateData[fieldName] = strconv.FormatInt(ns.UnixMilli(), 10)
					}
				} else {
					// 如果旧值解析失败，说明有变化
					updateData[fieldName] = strconv.FormatInt(ns.UnixMilli(), 10)
				}
			}
		case "number":
			if nn, ok1 := toFloat64(nfv); ok1 {
				if on, ok2 := toFloat64(ofV); ok2 {
					if nn != on {
						updateData[fieldName] = nn // 确保为 float64
					}
				} else {
					updateData[fieldName] = nn
				}
			}
		case "url":
			if nfv.Kind() == reflect.Slice && nfv.Type().Elem().Kind() == reflect.Struct && nfv.Type().Elem().Name() == "CellTextValue" {
				ns := nfv.Interface().([]CellTextValue)
				if os, ok := ofV.Interface().([]CellTextValue); ok {
					if len(ns) != len(os) {
						updateData[fieldName] = ns
					} else {
						for i := range ns {
							if ns[i].Text != os[i].Text || ns[i].Link != os[i].Link {
								updateData[fieldName] = ns
								break
							}
						}
					}
				} else {
					updateData[fieldName] = ns
				}
			} else if nfv.Kind() == reflect.Struct && nfv.Type() == reflect.TypeOf(CellTextValue{}) {
				ns := nfv.Interface().(CellTextValue)
				if os, ok := ofV.Interface().(CellTextValue); ok {
					if ns.Text != os.Text || ns.Link != os.Link {
						updateData[fieldName] = []CellTextValue{ns}
					}
				} else {
					updateData[fieldName] = []CellTextValue{ns}
				}
			} else if nfv.Kind() == reflect.Slice && nfv.Type().Elem().Kind() == reflect.String {
				ns := nfv.Interface().([]string)
				if os, ok := ofV.Interface().([]string); ok {
					if len(ns) != len(os) {
						updateData[fieldName] = []CellTextValue{{Text: ns[0], Type: "url", Link: ns[0]}}
					} else {
						for i := range ns {
							if ns[i] != os[i] {
								updateData[fieldName] = []CellTextValue{{Text: ns[i], Type: "url", Link: ns[i]}}
								break
							}
						}
					}
				} else {
					updateData[fieldName] = ns
				}
			} else if nfv.Kind() == reflect.String && ofV.Kind() == reflect.String {
				ns, os := nfv.String(), ofV.String()
				if ns != os {
					updateData[fieldName] = []CellTextValue{{Text: ns, Type: "url", Link: ns}}
				}
			}
		case "image":
			if nfv.Kind() == reflect.Slice && nfv.Type().Elem().Kind() == reflect.Struct && nfv.Type().Elem().Name() == "CellImageValue" {
				ns := nfv.Interface().([]CellImageValue)
				if os, ok := ofV.Interface().([]CellImageValue); ok {
					if len(ns) != len(os) {
						updateData[fieldName] = ns
					} else {
						for i := range ns {
							// if ns[i].ID != os[i].ID || ns[i].Title != os[i].Title || ns[i].ImageUrl != os[i].ImageUrl {
							if ns[i].ID != os[i].ID { // 图片ID不同，说明有变化
								updateData[fieldName] = ns
								break
							}
						}
					}
				} else {
					updateData[fieldName] = ns
				}
			} else if nfv.Kind() == reflect.Struct && nfv.Type() == reflect.TypeOf(CellImageValue{}) {
				ns := nfv.Interface().(CellImageValue)
				if os, ok := ofV.Interface().(CellImageValue); ok {
					// if ns[i].ID != os[i].ID || ns[i].Title != os[i].Title || ns[i].ImageUrl != os[i].ImageUrl {
					if ns.ID != os.ID { // 图片ID不同，说明有变化
						updateData[fieldName] = []CellImageValue{ns}
					}
				} else {
					updateData[fieldName] = []CellImageValue{ns}
				}
			} else if nfv.Kind() == reflect.Slice && nfv.Type().Elem().Kind() == reflect.String {
				ns := nfv.Interface().([]string)
				if os, ok := ofV.Interface().([]string); ok {
					if len(ns) != len(os) {
						updateData[fieldName] = []CellImageValue{{ImageUrl: ns[0]}}
					} else {
						for i := range ns {
							if ns[i] != os[i] { // 图片URL不同，说明有变化
								updateData[fieldName] = []CellImageValue{{ImageUrl: ns[i]}}
								break
							}
						}
					}
				} else {
					updateData[fieldName] = ns
				}
			} else if nfv.Kind() == reflect.String && ofV.Kind() == reflect.String {
				ns, os := nfv.String(), ofV.String()
				if ns != os { // 图片URL不同，说明有变化
					updateData[fieldName] = []CellImageValue{{ImageUrl: ns}}
				}
			}
		}
	}
	return updateData
}

// BuildSorts 解析结构体字段的 sort tag，返回排序规则
func BuildSorts[T any](data T) []Sort {
	var result []Sort
	t := reflect.TypeOf(data)
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		return result
	}
	type sortField struct {
		order int
		desc  bool
		title string
	}
	var sortFields []sortField
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		sortTag := f.Tag.Get("sort")
		fieldTitle := f.Tag.Get("name")
		if sortTag == "" || fieldTitle == "" {
			continue
		}
		parts := strings.Split(sortTag, "_")
		if len(parts) != 3 {
			continue
		}
		orderStr := strings.TrimPrefix(parts[0], "idx")
		order, _ := strconv.Atoi(orderStr)
		desc := false
		switch strings.ToLower(parts[2]) {
		case "true", "1", "yes":
			desc = true
		}
		sortFields = append(sortFields, sortField{
			order: order,
			desc:  desc,
			title: fieldTitle,
		})
	}
	sort.SliceStable(sortFields, func(i, j int) bool {
		return sortFields[i].order < sortFields[j].order
	})
	for _, sf := range sortFields {
		result = append(result, Sort{
			FieldTitle: sf.title,
			Desc:       sf.desc,
		})
	}
	if len(result) == 0 {
		return nil
	}
	return result
}

// Cell 为单元格值的通用表示
type Cell struct{ v any }

// ParseCell 将 value 解析为单个单元格的值
func ParseCell(v any) *Cell {
	return &Cell{v: v}
}

// GetText 尝试以文本形式获取单元格值
func (c *Cell) GetText() []string {
	var texts []string
	switch t := c.v.(type) {
	case []any:
		if len(t) > 0 {
			for _, v := range t {
				texts = append(texts, ParseCell(v).GetText()...)
			}
		}
	case string:
		return []string{t}
	case map[string]any:
		// 内容为文本(值为text)、内容为链接(值为url)
		if s, ok := t["type"].(string); ok {
			if s == "text" {
				if text, ok := t["text"].(string); ok {
					return []string{text}
				}
			} else if s == "url" {
				if link, ok := t["link"].(string); ok {
					return []string{link}
				}
			}
		}
		// 默认兜底返回text
		if s, ok := t["text"].(string); ok {
			return []string{s}
		}
	case float64:
		return []string{fmt.Sprintf("%v", t)}
	case int64:
		return []string{fmt.Sprintf("%d", t)}
	case int:
		return []string{fmt.Sprintf("%d", t)}
	}
	return texts
}

// GetFloat 尝试以浮点形式获取单元格值
func (c *Cell) GetFloat() float64 {
	switch t := c.v.(type) {
	case float64:
		return t
	case float32:
		return float64(t)
	case int64:
		return float64(t)
	case int:
		return float64(t)
	}
	return 0
}

// GetTime 尝试以时间形式获取单元格值
func (c *Cell) GetTime() time.Time {
	switch t := c.v.(type) {
	case string:
		n, _ := strconv.ParseInt(strings.TrimSpace(t), 10, 64)
		return unixAuto(n)
	case float64:
		return unixAuto(int64(t))
	case int64:
		return unixAuto(t)
	case int:
		return unixAuto(int64(t))
	default:
		return time.Time{}
	}
}

// GetUrl 尝试以URL形式获取单元格值
func (c *Cell) GetUrl() []CellTextValue {
	var urls []CellTextValue
	switch t := c.v.(type) {
	case []any:
		if len(t) > 0 {
			for _, v := range t {
				urls = append(urls, ParseCell(v).GetUrl()...)
			}
		}
	case string:
		return []CellTextValue{{Text: t, Type: "text"}}
	case CellTextValue:
		return []CellTextValue{t}
	case map[string]any:
		var tmpUrl CellTextValue
		if text, ok := t["text"].(string); ok {
			tmpUrl.Text = text
		}
		if link, ok := t["link"].(string); ok {
			tmpUrl.Link = link
		}
		if typ, ok := t["type"].(string); ok {
			tmpUrl.Type = typ
		}
		return []CellTextValue{tmpUrl}
	}
	return urls
}

// GetImage 尝试以图片URL形式获取单元格值
func (c *Cell) GetImage() []CellImageValue {
	var images []CellImageValue
	switch t := c.v.(type) {
	case []any:
		if len(t) > 0 {
			for _, v := range t {
				images = append(images, ParseCell(v).GetImage()...)
			}
		}
	case CellImageValue:
		return []CellImageValue{t}
	case map[string]any:
		var tmpImage CellImageValue
		if id, ok := t["id"].(string); ok {
			tmpImage.ID = id
		}
		if title, ok := t["title"].(string); ok {
			tmpImage.Title = title
		}
		if url, ok := t["image_url"].(string); ok {
			tmpImage.ImageUrl = url
		}
		if width, ok := t["width"].(float64); ok {
			tmpImage.Width = int32(width)
		}
		if height, ok := t["height"].(float64); ok {
			tmpImage.Height = int32(height)
		}
		return []CellImageValue{tmpImage}
	}
	return images
}

// toFloat64 将反射值转换为float64
func toFloat64(v reflect.Value) (float64, bool) {
	switch v.Kind() {
	case reflect.Float32, reflect.Float64:
		return v.Float(), true
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return float64(v.Int()), true
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return float64(v.Uint()), true
	default:
		return 0, false
	}
}

// toTime 将反射值转换为time.Time
func toTime(v reflect.Value) (time.Time, bool) {
	// 解引用指针
	for v.Kind() == reflect.Pointer {
		if v.IsNil() {
			return time.Time{}, false
		}
		v = v.Elem()
	}
	// 必须是 time.Time 类型
	if v.Type() == reflect.TypeOf(time.Time{}) {
		t, ok := v.Interface().(time.Time)
		if !ok {
			return time.Time{}, false
		}
		return t, true
	}
	// 支持 string 毫秒时间戳或 RFC3339 文本，可按需扩展
	if v.Kind() == reflect.String {
		// 尝试解析 RFC3339
		if tm, err := time.Parse(time.RFC3339, v.String()); err == nil {
			return tm, true
		}
	}
	return time.Time{}, false
}

// unixAuto 自适应时间戳转换
func unixAuto(n int64) time.Time {
	if n <= 0 {
		return time.Time{}
	}
	// 毫秒级
	if n > 1e12 {
		sec := n / 1000
		nsec := (n % 1000) * int64(time.Millisecond)
		return time.Unix(sec, nsec).Local()
	}
	// 秒级
	return time.Unix(n, 0).Local()
}

// GetFileNameFromUrl 从URL中解析文件名
func GetFileNameFromUrl(urlStr string) string {
	// 检查URL是否为空
	if urlStr == "" {
		return ""
	}

	// 解析URL
	u, err := url.Parse(urlStr)
	if err != nil || u == nil {
		return ""
	}

	// 解码URL路径
	decodedPath, err := url.QueryUnescape(u.Path)
	if err != nil {
		// 如果解码失败，使用原始路径
		decodedPath = u.Path
	}

	// 获取文件名
	fileName := filepath.Base(decodedPath)

	return fileName
}