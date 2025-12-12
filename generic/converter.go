package generic

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/stonehill-2345/go-aitable/model"
)

// CellTextValue 文本类型
type CellTextValue struct {
	Type string `json:"type,omitempty"`
	Text string `json:"text,omitempty"`
	Link string `json:"link,omitempty"`
}

// CellImageValue 图片类型
type CellImageValue struct {
	ID       string `json:"id,omitempty"`
	Title    string `json:"title,omitempty"`
	ImageUrl string `json:"image_url,omitempty"`
	Width    int    `json:"width,omitempty"`
	Height   int    `json:"height,omitempty"`
}

// Cell 定义单元格接口
type Cell interface {
	GetFloat() float64
	GetText() []string
	GetUrl() []CellTextValue
	GetImages() []CellImageValue
	IsEmpty() bool
}

// GenericCell 实现Cell接口
type GenericCell struct {
	original any
	text     []string
	url      []CellTextValue
	images   []CellImageValue
	number   float64
	isSet    bool
}

// ParseCell 解析单元格数据
func ParseCell(v any) Cell {
	cell := &GenericCell{original: v}
	cell.parse()
	return cell
}

// parse 解析原始数据
func (c *GenericCell) parse() {
	if c.isSet {
		return
	}

	switch val := c.original.(type) {
	case string:
		c.text = []string{val}
	case float64:
		c.number = val
		c.text = []string{strconv.FormatFloat(val, 'f', -1, 64)}
	case int:
		c.number = float64(val)
		c.text = []string{strconv.Itoa(val)}
	case []interface{}:
		c.parseArray(val)
	case map[string]interface{}:
		c.parseMap(val)
	case time.Time:
		c.text = []string{val.Format(time.RFC3339)}
	default:
		c.text = []string{fmt.Sprintf("%v", val)}
	}

	c.isSet = true
}

// parseArray 解析数组类型
func (c *GenericCell) parseArray(val []interface{}) {
	if len(val) == 0 {
		return
	}

	first := val[0]
	switch first.(type) {
	case map[string]interface{}:
		for _, item := range val {
			if m, ok := item.(map[string]interface{}); ok {
				if link, ok := c.parseLink(m); ok {
					c.url = append(c.url, link)
					c.text = append(c.text, link.Text)
				} else if image, ok := c.parseImage(m); ok {
					c.images = append(c.images, image)
				}
			}
		}
	default:
		for _, item := range val {
			c.text = append(c.text, fmt.Sprintf("%v", item))
		}
	}
}

// parseMap 解析映射类型
func (c *GenericCell) parseMap(val map[string]interface{}) {
	if link, ok := c.parseLink(val); ok {
		c.url = append(c.url, link)
		c.text = append(c.text, link.Text)
	} else if image, ok := c.parseImage(val); ok {
		c.images = append(c.images, image)
	} else {
		c.text = []string{fmt.Sprintf("%v", val)}
	}
}

// parseLink 解析链接
func (c *GenericCell) parseLink(m map[string]interface{}) (CellTextValue, bool) {
	if m["text"] == nil {
		return CellTextValue{}, false
	}

	text, ok := m["text"].(string)
	if !ok {
		return CellTextValue{}, false
	}

	linkType := ""
	if t, ok := m["type"].(string); ok {
		linkType = t
	}

	link := ""
	if l, ok := m["link"].(string); ok {
		link = l
	}

	return CellTextValue{
		Type: linkType,
		Text: text,
		Link: link,
	}, true
}

// parseImage 解析图片
func (c *GenericCell) parseImage(m map[string]interface{}) (CellImageValue, bool) {
	if m["image_url"] == nil {
		return CellImageValue{}, false
	}

	imageUrl, ok := m["image_url"].(string)
	if !ok {
		return CellImageValue{}, false
	}

	id := ""
	if i, ok := m["id"].(string); ok {
		id = i
	}

	title := ""
	if t, ok := m["title"].(string); ok {
		title = t
	}

	width := 0
	height := 0

	if w, ok := m["width"].(float64); ok {
		width = int(w)
	}

	if h, ok := m["height"].(float64); ok {
		height = int(h)
	}

	return CellImageValue{
		ID:       id,
		Title:    title,
		ImageUrl: imageUrl,
		Width:    width,
		Height:   height,
	}, true
}

// GetFloat 获取数字值
func (c *GenericCell) GetFloat() float64 {
	c.parse()
	return c.number
}

// GetText 获取文本值
func (c *GenericCell) GetText() []string {
	c.parse()
	return c.text
}

// GetUrl 获取链接值
func (c *GenericCell) GetUrl() []CellTextValue {
	c.parse()
	return c.url
}

// GetImages 获取图片值
func (c *GenericCell) GetImages() []CellImageValue {
	c.parse()
	return c.images
}

// IsEmpty 检查是否为空
func (c *GenericCell) IsEmpty() bool {
	c.parse()
	return len(c.text) == 0
}

// ParseTableRecord 解析表格记录
func ParseTableRecord[T any](values map[string]any) T {
	var result T
	resultType := reflect.TypeOf(result)

	// 如果T是指针类型，创建一个非nil的指针
	if resultType.Kind() == reflect.Ptr {
		// 创建结构体实例
		structType := resultType.Elem()
		structValue := reflect.New(structType)
		// 将结构体实例赋值给result
		reflect.ValueOf(&result).Elem().Set(structValue)
		// 获取结构体值
		v := structValue.Elem()
		parseRecordValues(v, values)
	} else if resultType.Kind() == reflect.Struct {
		// 如果T是结构体类型，直接处理
		v := reflect.ValueOf(&result).Elem()
		parseRecordValues(v, values)
	}

	return result
}

// parseRecordValues 解析记录值到结构体字段
func parseRecordValues(v reflect.Value, values map[string]any) {
	// 确保我们处理的是结构体
	if v.Kind() != reflect.Struct {
		return
	}

	for i := 0; i < v.Type().NumField(); i++ {
		field := v.Type().Field(i)
		fieldName := field.Tag.Get("name")
		fieldType := field.Tag.Get("type")

		if fieldName == "" || fieldType == "" {
			continue
		}

		if field.PkgPath != "" {
			continue
		}

		fieldValue := v.Field(i)
		if !fieldValue.IsValid() || !fieldValue.CanSet() {
			continue
		}

		rawValue, ok := values[fieldName]
		if !ok {
			continue
		}

		if fieldType == "date" {
			if fieldValue.Type() == reflect.TypeOf(time.Time{}) {
				var timestamp int64

				switch v := rawValue.(type) {
				case string:
					if ts, err := strconv.ParseInt(v, 10, 64); err == nil {
						timestamp = ts
					}
				case float64:
					timestamp = int64(v)
				case int64:
					timestamp = v
				}

				if timestamp > 0 {
					t := time.UnixMilli(timestamp)
					fieldValue.Set(reflect.ValueOf(t))
				}
			}
		} else if fieldType == "number" {
			if fieldValue.Kind() == reflect.Float64 {
				switch v := rawValue.(type) {
				case float64:
					fieldValue.SetFloat(v)
				case int:
					fieldValue.SetFloat(float64(v))
				case int64:
					fieldValue.SetFloat(float64(v))
				case string:
					if f, err := strconv.ParseFloat(v, 64); err == nil {
						fieldValue.SetFloat(f)
					}
				}
			}
		} else if fieldType == "text" {
			if fieldValue.Kind() == reflect.String {
				switch v := rawValue.(type) {
				case string:
					fieldValue.SetString(v)
				case []interface{}:
					if len(v) > 0 {
						if m, ok := v[0].(map[string]interface{}); ok {
							if text, ok := m["text"].(string); ok {
								fieldValue.SetString(text)
							}
						}
					}
				}
			}
		} else if fieldType == "option" {
			if fieldValue.Kind() == reflect.Slice && fieldValue.Type().Elem().Kind() == reflect.String {
				var texts []string

				if arr, ok := rawValue.([]interface{}); ok {
					for _, item := range arr {
						if m, ok := item.(map[string]interface{}); ok {
							if text, ok := m["text"].(string); ok {
								texts = append(texts, text)
							}
						}
					}
				}

				fieldValue.Set(reflect.ValueOf(texts))
			} else if fieldValue.Kind() == reflect.String {
				if arr, ok := rawValue.([]interface{}); ok && len(arr) > 0 {
					if m, ok := arr[0].(map[string]interface{}); ok {
						if text, ok := m["text"].(string); ok {
							fieldValue.SetString(text)
						}
					}
				}
			}
		} else if fieldType == "image" {
			if fieldValue.Kind() == reflect.Slice {
				elemType := fieldValue.Type().Elem()

				if arr, ok := rawValue.([]interface{}); ok {
					newSlice := reflect.MakeSlice(fieldValue.Type(), 0, len(arr))

					for _, item := range arr {
						if m, ok := item.(map[string]interface{}); ok {
							newElem := reflect.New(elemType).Elem()

							for j := 0; j < elemType.NumField(); j++ {
								elemField := elemType.Field(j)
								elemFieldName := elemField.Name
								elemFieldValue := newElem.FieldByName(elemFieldName)

								if !elemFieldValue.IsValid() || !elemFieldValue.CanSet() {
									continue
								}

								// 特殊处理图片URL字段映射
								fieldMapped := false
								if fieldType == "image" && elemFieldName == "URL" {
									if imageURL, ok := m["image_url"].(string); ok {
										elemFieldValue.SetString(imageURL)
										fieldMapped = true
									}
								}

								if !fieldMapped {
									var jsonFieldName string
									if tag, ok := elemField.Tag.Lookup("json"); ok {
										jsonFieldName = strings.Split(tag, ",")[0]
									} else {
										jsonFieldName = strings.ToLower(elemFieldName[:1]) + elemFieldName[1:]
										for k := 1; k < len(jsonFieldName); k++ {
											if unicode.IsUpper(rune(jsonFieldName[k])) {
												jsonFieldName = jsonFieldName[:k] + "_" + strings.ToLower(jsonFieldName[k:])
												break
											}
										}
									}

									rawFieldValue, ok := m[jsonFieldName]
									if !ok {
										continue
									}

									switch elemFieldValue.Kind() {
									case reflect.String:
										if s, ok := rawFieldValue.(string); ok {
											elemFieldValue.SetString(s)
										}
									case reflect.Int, reflect.Int32, reflect.Int64:
										switch v := rawFieldValue.(type) {
										case float64:
											elemFieldValue.SetInt(int64(v))
										case int:
											elemFieldValue.SetInt(int64(v))
										case int64:
											elemFieldValue.SetInt(v)
										case int32:
											elemFieldValue.SetInt(int64(v))
										}
									}
								}
							}

							newSlice = reflect.Append(newSlice, newElem)
						}
					}

					if newSlice.Len() > 0 {
						fieldValue.Set(newSlice)
					}
				}
			}
		}
	}
}

// BusinessModel 定义业务模型接口
// type BusinessModel interface {
// 	GetRecordID() string
// 	SetRecordID(string)
// 	IsBusinessModel()
// }

// StandardModel 定义标准模型接口
type StandardModel[S model.BusinessModel] interface {
	GetRecordID() string
	GetValues() map[string]interface{}
}

// ModelConverter 定义模型转换器接口
type ModelConverter[S StandardModel[B], B model.BusinessModel, T model.BusinessModel] interface {
	StandardToBusiness(standard S) (T, error)
	BusinessToStandard(business B) (S, error)
}

// GenericConverter 实现ModelConverter接口
type GenericConverter[S StandardModel[B], B model.BusinessModel, T model.BusinessModel] struct {
	FieldMap map[string]string
}

// NewGenericConverter 创建转换器实例
func NewGenericConverter[S StandardModel[B], B model.BusinessModel, T model.BusinessModel](fieldMap map[string]string) *GenericConverter[S, B, T] {
	return &GenericConverter[S, B, T]{
		FieldMap: fieldMap,
	}
}

// StandardToBusiness 标准模型转业务模型
func (c *GenericConverter[S, B, T]) StandardToBusiness(standard S) (T, error) {
	stdVal := reflect.ValueOf(standard)
	if stdVal.Kind() == reflect.Ptr {
		stdVal = stdVal.Elem()
	}

	values := stdVal.FieldByName("Values").Interface().(map[string]interface{})
	business := ParseTableRecord[T](values)

	recordID := standard.GetRecordID()

	// 获取business的指针，以便调用指针接收器的方法
	businessVal := reflect.ValueOf(&business)
	if businessVal.Kind() == reflect.Ptr {
		businessVal = businessVal.Elem()
	}

	// 调用SetRecordID方法
	setRecordIDMethod := businessVal.MethodByName("SetRecordID")
	if setRecordIDMethod.IsValid() {
		setRecordIDMethod.Call([]reflect.Value{reflect.ValueOf(recordID)})
	}

	return business, nil
}

// BusinessToStandard 业务模型转标准模型
func (c *GenericConverter[S, B, T]) BusinessToStandard(business T) (S, error) {
	var standard S

	stdVal := reflect.ValueOf(&standard).Elem()

	// 如果S是指针类型，确保创建一个非nil的实例
	if stdVal.Kind() == reflect.Ptr {
		// 创建指针指向的类型的实例
		pointedType := stdVal.Type().Elem()
		newInstance := reflect.New(pointedType)
		stdVal.Set(newInstance)
		// 现在stdVal是指向新实例的指针，我们需要获取实例本身
		stdVal = newInstance.Elem()
	}

	recordIDField := stdVal.FieldByName("RecordID")
	if recordIDField.IsValid() && recordIDField.CanSet() {
		recordIDField.SetString(business.GetRecordID())
	}

	values := make(map[string]interface{})

	bizVal := reflect.ValueOf(business)
	if bizVal.Kind() == reflect.Ptr {
		bizVal = bizVal.Elem()
	}

	bizType := bizVal.Type()
	for i := 0; i < bizType.NumField(); i++ {
		field := bizType.Field(i)
		fieldName := field.Tag.Get("name")
		if fieldName == "" {
			continue
		}

		fieldValue := bizVal.Field(i)
		fieldType := field.Tag.Get("type")
		// 调试信息
		// fmt.Printf("DEBUG: Field: %s, Name: %s, TypeTag: %s, Kind: %s, Type: %s, IsSlice: %t\n",field.Name, fieldName, fieldType, fieldValue.Kind(), fieldValue.Type(), fieldValue.Kind() == reflect.Slice)

		// 特殊处理图片类型
		if fieldName == "头像" || fieldType == "image" { // 更宽松的条件，确保能触发图片处理逻辑
			// fmt.Printf("DEBUG: Image field detected: %s\n", fieldName)
			// 获取model.ImageValue的类型
			coreImageType := reflect.TypeOf((*model.ImageValue)(nil)).Elem()
			if fieldValue.Type().Elem() == coreImageType {
				var imageValues []map[string]interface{}
				for j := 0; j < fieldValue.Len(); j++ {
					imageVal := fieldValue.Index(j)
					imageMap := make(map[string]interface{})
					imageMap["type"] = "image"
					imageMap["image_url"] = imageVal.FieldByName("URL").Interface()
					imageMap["width"] = imageVal.FieldByName("Width").Interface()
					imageMap["height"] = imageVal.FieldByName("Height").Interface()
					imageValues = append(imageValues, imageMap)
				}
				values[fieldName] = imageValues
				continue
			}
		}

		// 特殊处理选项类型
		if fieldType == "option" {
			// 处理字符串切片类型选项
			if fieldValue.Kind() == reflect.Slice && fieldValue.Type().Elem().Kind() == reflect.String {
				var optionValues []map[string]interface{}
				for j := 0; j < fieldValue.Len(); j++ {
					optionVal := fieldValue.Index(j)
					optionMap := make(map[string]interface{})
					optionMap["type"] = "text"
					optionMap["text"] = optionVal.Interface()
					optionValues = append(optionValues, optionMap)
				}
				values[fieldName] = optionValues
				continue
			}
			// 处理字符串类型选项
			if fieldValue.Kind() == reflect.String {
				optionValue := fieldValue.String()
				if optionValue != "" {
					optionMap := make(map[string]interface{})
					optionMap["type"] = "text"
					optionMap["text"] = optionValue
					values[fieldName] = []map[string]interface{}{optionMap}
				}
				continue
			}
		}

		// 默认处理
		values[fieldName] = fieldValue.Interface()
	}

	valuesField := stdVal.FieldByName("Values")
	if valuesField.IsValid() && valuesField.CanSet() {
		valuesField.Set(reflect.ValueOf(values))
	}

	return standard, nil
}

// BatchConvert 批量转换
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
