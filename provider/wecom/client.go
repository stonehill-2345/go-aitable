package wecom

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	jsoniter "github.com/json-iterator/go"
	"github.com/stonehill-2345/go-aitable/api"
	"github.com/stonehill-2345/go-aitable/generic"
	"github.com/stonehill-2345/go-aitable/internal/cache"
	"github.com/stonehill-2345/go-aitable/internal/logger"
	"github.com/stonehill-2345/go-aitable/model"
	"github.com/stonehill-2345/go-aitable/option"
)

// 定义自定义类型作为context键，避免键冲突
type contextKey string

// AccessTokenExpiredKey 用于标识token过期的context键
const AccessTokenExpiredKey = contextKey("access_token_expired")

// Client 企微智能表客户端
type Client struct {
	config     option.WeComConfig
	httpClient *http.Client
	tokenCache option.TokenCache
	logger     option.Logger
}

// NewClient 创建企微智能表客户端
func NewClient(config option.WeComConfig) (*Client, error) {
	// 设置默认值
	if config.QiWeiDomain == "" {
		config.QiWeiDomain = "https://qyapi.weixin.qq.com"
	}
	if config.Timeout == 0 {
		config.Timeout = 15 * time.Second
	}

	// 验证必填配置
	if config.AppSecret == "" {
		return nil, fmt.Errorf("appSecret is required")
	}

	// 初始化HTTP客户端
	httpClient := &http.Client{
		Timeout: config.Timeout,
	}

	// 如果提供了自定义HTTP客户端，则使用自定义客户端
	if config.HTTPClient != nil {
		httpClient = config.HTTPClient.(*http.Client)
	}

	// 初始化日志
	var log option.Logger
	log = logger.NewDefaultLogger(config.Debug)
	if config.Logger != nil {
		log = config.Logger
	}

	// 初始化Token缓存
	var tokenCache option.TokenCache
	tokenCache = cache.NewMemoryCache()
	if config.TokenCache != nil {
		tokenCache = config.TokenCache
	}

	// 初始化客户端
	c := &Client{
		config:     config,
		httpClient: httpClient,
		tokenCache: tokenCache,
		logger:     log,
		// appSecretMap: make(map[string]string),
	}

	// 添加默认应用密钥
	// c.appSecretMap[config.AppKey] = config.AppSecret

	return c, nil
}

// WeComRecord 企微记录模型，实现BusinessModel接口
type WeComRecord struct {
	RecordID   string                 `json:"record_id"`
	Values     map[string]interface{} `json:"values"`
	CreateTime time.Time              `json:"create_time"`
	UpdateTime time.Time              `json:"update_time"`
}

// GetRecordID 获取记录ID
func (r WeComRecord) GetRecordID() string {
	return r.RecordID
}

// SetRecordID 设置记录ID
func (r WeComRecord) SetRecordID(id string) {
	r.RecordID = id
}

// IsBusinessModel 空方法，仅用于约束
func (r WeComRecord) IsBusinessModel() {}

// RecordServiceImpl 泛型记录服务实现
type RecordServiceImpl[T model.BusinessModel] struct {
	client    *Client
	converter *generic.GenericConverter[*model.StandardRecord, WeComRecord, T]
	fieldMap  map[string]string
}

// NewRecordService 创建泛型记录服务实例
func NewRecordService[T model.BusinessModel](client *Client) api.RecordService[T] {
	// 默认字段映射
	fieldMap := make(map[string]string)

	return &RecordServiceImpl[T]{
		client:    client,
		converter: generic.NewGenericConverter[*model.StandardRecord, WeComRecord, T](fieldMap),
		fieldMap:  fieldMap,
	}
}

// TableServiceImpl 表格服务实现
type TableServiceImpl struct {
	client *Client
}

// NewTableService 创建表格服务实例
func NewTableService(client *Client) api.TableService {
	return &TableServiceImpl{
		client: client,
	}
}

// CreateTable 创建表格
func (s *TableServiceImpl) CreateTable(ctx context.Context, req *api.CreateTableRequest) (*api.CreateTableResponse, error) {
	// 构建请求
	wecomReq := &CreateDocRequest{
		DocType:    uint32(req.DocType),
		DocName:    req.DocName,
		AdminUsers: req.AdminUsers,
	}

	// 调用API创建文档
	resp, err := s.client.CreateDoc(ctx, wecomReq)
	if err != nil {
		return nil, err
	}

	tableInfo := &api.TableInfo{
		DocID: resp.DocID,
		URL:   resp.URL,
	}

	return &api.CreateTableResponse{
		TableInfo: tableInfo,
	}, nil
}

// GetSheets 查询子表
func (s *TableServiceImpl) GetSheets(ctx context.Context, req *api.GetSheetsRequest) (*api.GetSheetsResponse, error) {
	// 构建请求
	wecomReq := &GetSheetRequest{
		DocID:            req.DocID,
		SheetID:          req.SheetID,
		NeedAllTypeSheet: req.NeedAllTypeSheet,
	}

	// 调用API查询子表
	resp, err := s.client.GetSheet(ctx, wecomReq)
	if err != nil {
		return nil, err
	}

	// 转换为api.SheetInfo列表
	apiSheetInfos := make([]api.SheetInfo, len(resp.SheetList))
	for i, sheetInfo := range resp.SheetList {
		apiSheetInfos[i] = api.SheetInfo{
			SheetID:   sheetInfo.SheetID,
			Title:     sheetInfo.Title,
			IsVisible: sheetInfo.IsVisible,
			Type:      sheetInfo.Type,
		}
	}

	return &api.GetSheetsResponse{
		Sheets: apiSheetInfos,
	}, nil
}

// GetRecords 获取记录列表
func (s *RecordServiceImpl[T]) GetRecords(ctx context.Context, req *api.GetRecordsRequest) (*api.GetRecordsResponse[T], error) {
	// 处理选项
	options := &api.RecordOptions{}
	if req.Options != nil {
		options = req.Options
	}

	// 构建企微请求
	wecomReq := &GetRecordsRequest{
		DocID:   req.DocID,
		SheetID: req.SheetID,
		ViewID:  options.ViewID,
		Offset:  (options.PageNum - 1) * options.PageSize,
		Limit:   options.PageSize,
	}

	// 调用企微API
	resp, err := s.client.GetRecords(ctx, wecomReq)
	if err != nil {
		return nil, err
	}

	s.client.logger.Info("GetRecords resp: %v", resp)

	// 转换为标准模型
	standardRecords := make([]*model.StandardRecord, 0, len(resp.Records))
	for _, record := range resp.Records {
		// 转换企微记录到标准记录
		standardRecord, err := s.convertWeComRecordToStandard(record)
		if err != nil {
			return nil, err
		}
		standardRecords = append(standardRecords, &standardRecord)
	}

	// 转换为业务模型
	businessRecords := make([]T, 0, len(standardRecords))
	for _, standard := range standardRecords {
		business, err := s.converter.StandardToBusiness(standard)
		if err != nil {
			return nil, err
		}
		businessRecords = append(businessRecords, business)
	}

	return &api.GetRecordsResponse[T]{
		Records: businessRecords,
		Total:   int64(resp.Total),
	}, nil
}

// CreateRecords 创建记录
func (s *RecordServiceImpl[T]) CreateRecords(ctx context.Context, req *api.CreateRecordsRequest[T]) (*api.CreateRecordsResponse, error) {
	// 转换为企微请求
	wecomRecords := make([]struct {
		Values map[string]any `json:"values"`
	}, 0, len(req.Records))

	// 使用 BuildTableRecord 构建动态值
	for _, businessRecord := range req.Records {
		// 直接使用业务模型构建动态记录
		values := BuildTableRecord(businessRecord)
		wecomRecords = append(wecomRecords, struct {
			Values map[string]any `json:"values"`
		}{
			Values: values,
		})
	}

	// 构建请求
	wecomReq := &AddRecordsRequest{
		DocID:   req.DocID,
		SheetID: req.SheetID,
		Records: wecomRecords,
	}

	// 调用企微API
	resp, err := s.client.AddRecords(ctx, wecomReq)
	if err != nil {
		return nil, err
	}

	// 提取记录ID
	recordIDs := make([]string, 0, len(resp.Records))
	for _, record := range resp.Records {
		recordIDs = append(recordIDs, record.RecordID)
	}

	return &api.CreateRecordsResponse{
		RecordIDs: recordIDs,
	}, nil
}

// UpdateRecords 更新记录
func (s *RecordServiceImpl[T]) UpdateRecords(ctx context.Context, req *api.UpdateRecordsRequest[T]) error {
	// 转换为企微请求
	wecomRecords := make([]struct {
		RecordID string         `json:"record_id"`
		Values   map[string]any `json:"values"`
	}, 0, len(req.Records))

	// 使用 CompareTableRecord 构建动态更新值
	for _, businessRecord := range req.Records {
		// 获取记录ID
		standardRecord, err := s.converter.BusinessToStandard(businessRecord)
		if err != nil {
			return err
		}
		recordID := standardRecord.GetRecordID()

		// 构建更新值
		values := BuildTableRecord(businessRecord)
		wecomRecords = append(wecomRecords, struct {
			RecordID string         `json:"record_id"`
			Values   map[string]any `json:"values"`
		}{
			RecordID: recordID,
			Values:   values,
		})
	}

	// 构建请求
	wecomReq := &UpdateRecordsRequest{
		DocID:   req.DocID,
		SheetID: req.SheetID,
		Records: wecomRecords,
	}

	// 调用企微API
	_, err := s.client.UpdateRecords(ctx, wecomReq)
	return err
}

// DeleteRecords 删除记录
func (s *RecordServiceImpl[T]) DeleteRecords(ctx context.Context, req *api.DeleteRecordsRequest[T]) error {
	// 提取记录ID
	recordIDs := make([]string, 0, len(req.Records))
	for _, record := range req.Records {
		recordIDs = append(recordIDs, record.GetRecordID())
	}

	// 构建请求
	wecomReq := &DeleteRecordsRequest{
		DocID:     req.DocID,
		SheetID:   req.SheetID,
		RecordIDs: recordIDs,
	}

	// 调用企微API
	_, err := s.client.DeleteRecords(ctx, wecomReq)
	return err
}

// CellOptionValue 选项值
type CellOptionValue struct {
	ID    string `json:"id,omitempty"`    // 选项ID
	Style int    `json:"style,omitempty"` // 样式
	Text  string `json:"text,omitempty"`  // 选项文本
}

// convertWeComRecordToStandard 转换企微记录到标准记录
func (s *RecordServiceImpl[T]) convertWeComRecordToStandard(record Record) (model.StandardRecord, error) {
	// 解析时间
	createTime, _ := time.Parse(time.RFC3339, record.CreateTime)
	updateTime, _ := time.Parse(time.RFC3339, record.UpdateTime)

	// 处理值，将复杂结构转换为简单格式
	values := make(map[string]interface{})
	for field, value := range record.Values {
		processedValue := s.processCellValue(value)
		values[field] = processedValue
	}

	return model.StandardRecord{
		RecordID:   record.RecordID,
		Values:     values,
		CreateTime: createTime,
		UpdateTime: updateTime,
	}, nil
}

// processCellValue 处理单元格值，将复杂结构转换为简单格式
func (s *RecordServiceImpl[T]) processCellValue(value interface{}) interface{} {
	switch v := value.(type) {
	case []interface{}:
		// 处理数组类型（单选、多选、文本、图片等）
		if len(v) == 0 {
			return nil
		}

		// 尝试将第一个元素转换为map
		firstItem, ok := v[0].(map[string]interface{})
		if !ok {
			return value
		}

		// 判断数组类型
		if _, hasText := firstItem["text"]; hasText {
			// 文本或单选类型
			if len(v) == 1 {
				// 单选或文本字段，返回text值
				if text, ok := firstItem["text"].(string); ok {
					return text
				}
			} else {
				// 多选字段，返回text数组
				textArray := make([]string, 0, len(v))
				for _, item := range v {
					if itemMap, ok := item.(map[string]interface{}); ok {
						if text, ok := itemMap["text"].(string); ok {
							textArray = append(textArray, text)
						}
					}
				}
				return textArray
			}
		} else if _, hasImageUrl := firstItem["image_url"]; hasImageUrl {
			// 图片类型，保留完整结构
			return value
		}

		return value

	default:
		// 简单类型，直接返回
		return value
	}
}

// TokenResponse 授权Token响应结构体
type TokenResponse struct {
	Code    int    `json:"code"`    // 200 表示OK
	Message string `json:"message"` // 描述信息
	Data    string `json:"data"`    // 授权token
}

type GetAccessTokenResponse struct {
	ErrorCode    int    `json:"errcode"`
	ErrorMessage string `json:"errmsg"`
	AccessToken  string `json:"access_token"`
	ExpiresIn    int    `json:"expires_in"`
}

// getAccessToken 获取token
func (c *Client) getAccessToken(ctx context.Context) (string, error) {
	// 生成缓存键
	cacheKey := fmt.Sprintf("qywesmartsheet:access_token:%s", c.config.AppSecret)

	if ctx.Value(AccessTokenExpiredKey) == nil {
		// 尝试从缓存获取
		token, err := c.tokenCache.Get(ctx, cacheKey)
		if err == nil && token != "" {
			c.logger.Info("get accessToken from cache success, cacheKey: %s, token: %s", cacheKey, token)
			return token, nil
		}
	}

	getAccessTokenUrl := fmt.Sprintf("%s/cgi-bin/gettoken?corpid=%s&corpsecret=%s", strings.TrimSuffix(c.config.QiWeiDomain, "/"), c.config.CorpID, c.config.AppSecret)
	resp, err := http.Get(getAccessTokenUrl)
	if err != nil {
		return "", err
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("failed to get WeCom access_token: unexpected status code %d", resp.StatusCode)
	}

	defer resp.Body.Close()
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	var response GetAccessTokenResponse
	err = json.Unmarshal(respBody, &response)
	if err != nil {
		return "", fmt.Errorf("failed to decode WeCom access_token response (body=%s): %w", string(respBody), err)
	}

	if response.ErrorCode != 0 {
		return "", fmt.Errorf("wecom returned error: code=%d, message=%s", response.ErrorCode, response.ErrorMessage)
	}

	// 缓存token
	if err := c.tokenCache.Set(ctx, cacheKey, response.AccessToken, time.Duration(response.ExpiresIn)*time.Second); err != nil {
		c.logger.Warn("Cache token failed", "err", err)
	} else {
		c.logger.Info("Cache token success, cacheKey: %s, expiresIn: %d", cacheKey, response.ExpiresIn)
	}

	return response.AccessToken, nil

}

// doRequest 发送HTTP请求
func (c *Client) doRequest(ctx context.Context, method, url string, body interface{}) ([]byte, error) {
	var reqBody []byte
	var err error

	// 序列化请求体
	if body != nil {
		reqBody, err = jsoniter.Marshal(body)
		if err != nil {
			c.logger.Error("Marshal request body error", "err", err)
			return nil, err
		}
	}

	// 构建请求
	req, err := http.NewRequest(method, url, strings.NewReader(string(reqBody)))
	if err != nil {
		c.logger.Error("Create request error", "err", err)
		return nil, err
	}

	// 添加请求头
	req.Header.Set("Content-Type", "application/json")

	// 发送请求
	resp, err := c.httpClient.Do(req)
	if err != nil {
		c.logger.Error("Call API error", "err", err)
		return nil, err
	}
	defer resp.Body.Close()

	// 读取响应
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		c.logger.Error("Read response error", "err", err)
		return nil, err
	}

	// 调试日志
	if c.config.Debug {
		c.logger.Debug("API Request",
			"method", method,
			"url", url,
			"request", string(reqBody),
			"response", string(respBody),
		)
	}

	return respBody, nil
}

// Sort 排序字段
type Sort struct {
	FieldTitle string `json:"field_title"` // 排序字段标题，必填
	Desc       bool   `json:"desc"`        // 是否进行降序排序，默认值为 false
}

// Record 记录信息
type Record struct {
	RecordID    string         `json:"record_id"`    // 记录ID
	CreateTime  string         `json:"create_time"`  // 创建时间
	UpdateTime  string         `json:"update_time"`  // 更新时间
	Values      map[string]any `json:"values"`       // 单元格值
	CreatorName string         `json:"creator_name"` // 创建者姓名
	UpdaterName string         `json:"updater_name"` // 更新者姓名
}

// CellTextValue 单元格值
type CellTextValue struct {
	Type string `json:"type,omitempty"` // 类型，内容为文本(值为text)、内容为链接(值为url)，非必填
	Text string `json:"text,omitempty"` // 文本内容，非必填
	Link string `json:"link,omitempty"` // 链接，当type时url时，表示链接跳转url，非必填
}

// CellImageValue 单元格值
type CellImageValue struct {
	ID       string `json:"id,omitempty"`        // 图片 ID,自定义id
	Title    string `json:"title,omitempty"`     // 图片标题
	ImageUrl string `json:"image_url,omitempty"` // 图片链接，通过上传图片接口获取
	Width    int32  `json:"width,omitempty"`     // 图片宽度
	Height   int32  `json:"height,omitempty"`    // 图片高度
}

// GetRecordsRequest 查询记录请求参数
type GetRecordsRequest struct {
	DocID   string `json:"docid"`    // 文档ID，必填
	SheetID string `json:"sheet_id"` // 表格ID，必填
	ViewID  string `json:"view_id"`  // 视图ID，必填 （注意使用一个不存在同步所有人配置视图ID，否则会返回非全量数据）
	Offset  int    `json:"offset"`   // 偏移量，必填
	Limit   int    `json:"limit"`    // 每页数量，必填
	Sort    []Sort `json:"sort"`     // 排序字段，非必填
}

// GetRecordsResponse 查询记录响应数据
type GetRecordsResponse struct {
	ErrCode int      `json:"errcode"`  // 错误码，0表示成功
	ErrMsg  string   `json:"errmsg"`   // 错误信息
	Total   int      `json:"total"`    // 总记录数
	HasMore bool     `json:"has_more"` // 是否还有更多记录
	Next    int      `json:"next"`     // 下一次查询的偏移量
	Records []Record `json:"records"`  // 记录列表
}

// GetRecords 查询记录
func (c *Client) GetRecords(ctx context.Context, req *GetRecordsRequest) (*GetRecordsResponse, error) {
	accessToken, err := c.getAccessToken(ctx)
	if err != nil {
		return nil, err
	}

	// 构建请求URL
	urlStr := fmt.Sprintf("%s/cgi-bin/wedoc/smartsheet/get_records?access_token=%s", c.config.QiWeiDomain, accessToken)

	// 发送请求
	respBody, err := c.doRequest(ctx, http.MethodPost, urlStr, req)
	if err != nil {
		c.logger.Error("GetRecords CallApi err", "err", err)
		return nil, err
	}

	// 解析响应
	var response GetRecordsResponse
	if err := jsoniter.Unmarshal(respBody, &response); err != nil {
		c.logger.Error("GetRecords Unmarshal err", "err", err, "response", string(respBody))
		return nil, err
	}

	// 检查响应状态
	if response.ErrCode != 0 {
		c.logger.Error("Get records failed", "errCode", response.ErrCode, "errMsg", response.ErrMsg)
		if response.ErrCode == 42001 && ctx.Value(AccessTokenExpiredKey) == nil {
			// token失效，重新获取
			newCtx := context.WithValue(ctx, AccessTokenExpiredKey, 1)
			c.getAccessToken(newCtx)
		}
		return nil, fmt.Errorf("接口返回错误, errCode:%d, errMsg:%s", response.ErrCode, response.ErrMsg)
	}

	return &response, nil
}

// AddRecordsRequest 新增记录请求参数
type AddRecordsRequest struct {
	DocID   string `json:"docid"`    // 文档ID，必填
	SheetID string `json:"sheet_id"` // 表格ID，必填
	KeyType string `json:"key_type"` // 键类型，必填，使用 CELL_VALUE_KEY_TYPE_FIELD_TITLE（key用字段标题表示）CELL_VALUE_KEY_TYPE_FIELD_ID	（key用字段ID表示）
	Records []struct {
		Values map[string]any `json:"values"` // 单元格值，必填
	} `json:"records"` // 记录列表，必填
}

// AddRecordsResponse 新增记录响应数据
type AddRecordsResponse struct {
	ErrCode int    `json:"errcode"` // 错误码，0表示成功
	ErrMsg  string `json:"errmsg"`  // 错误信息
	Records []struct {
		RecordID string `json:"record_id"` // 新增的记录ID
	} `json:"records"` // 新增的记录列表
}

// AddRecords 新增记录
func (c *Client) AddRecords(ctx context.Context, req *AddRecordsRequest) (*AddRecordsResponse, error) {
	// 获取access token
	accessToken, err := c.getAccessToken(ctx)
	if err != nil {
		return nil, err
	}

	// 设置默认值
	if req.KeyType == "" {
		req.KeyType = "CELL_VALUE_KEY_TYPE_FIELD_TITLE"
	}

	// 自动检测并处理图片字段
	for i := range req.Records {
		c.UploadAndReplaceImageURL(ctx, req.DocID, req.Records[i].Values)
	}
	c.logger.Info("AddRecords req", req)

	// 构建请求URL
	urlStr := fmt.Sprintf("%s/cgi-bin/wedoc/smartsheet/add_records?access_token=%s", c.config.QiWeiDomain, accessToken)

	// 发送请求
	respBody, err := c.doRequest(ctx, http.MethodPost, urlStr, req)
	if err != nil {
		c.logger.Error("AddRecords CallApi err", "err", err, "reqbody", string(respBody))
		return nil, err
	}

	// 解析响应
	var response AddRecordsResponse
	if err := jsoniter.Unmarshal(respBody, &response); err != nil {
		c.logger.Error("AddRecords Unmarshal err", "err", err, "reqbody", string(respBody), "response", string(respBody))
		return nil, err
	}

	// 检查响应状态
	if response.ErrCode != 0 {
		c.logger.Error("Add records failed", "errCode", response.ErrCode, "errMsg", response.ErrMsg)
		if response.ErrCode == 42001 && ctx.Value(AccessTokenExpiredKey) == nil {
			// token失效，重新获取
			newCtx := context.WithValue(ctx, AccessTokenExpiredKey, 1)
			c.getAccessToken(newCtx)
		}
		return nil, fmt.Errorf("接口返回错误, errCode:%d, errMsg:%s", response.ErrCode, response.ErrMsg)
	}

	return &response, nil
}

// UpdateRecordsRequest 更新记录请求参数
type UpdateRecordsRequest struct {
	DocID   string `json:"docid"`    // 文档ID，必填
	SheetID string `json:"sheet_id"` // 表格ID，必填
	KeyType string `json:"key_type"` // 键类型，必填，使用 CELL_VALUE_KEY_TYPE_FIELD_TITLE（key用字段标题表示）CELL_VALUE_KEY_TYPE_FIELD_ID	（key用字段ID表示）
	Records []struct {
		RecordID string         `json:"record_id"` // 记录ID，必填
		Values   map[string]any `json:"values"`    // 单元格值，必填
	} `json:"records"` // 记录列表，必填
}

// UpdateRecordsResponse 更新记录响应数据
type UpdateRecordsResponse struct {
	ErrCode int    `json:"errcode"` // 错误码，0表示成功
	ErrMsg  string `json:"errmsg"`  // 错误信息
}

// UpdateRecords 更新记录
func (c *Client) UpdateRecords(ctx context.Context, req *UpdateRecordsRequest) (*UpdateRecordsResponse, error) {
	// 获取access token
	accessToken, err := c.getAccessToken(ctx)
	if err != nil {
		return nil, err
	}

	// 设置默认值
	if req.KeyType == "" {
		req.KeyType = "CELL_VALUE_KEY_TYPE_FIELD_TITLE"
	}

	// 自动检测并处理图片字段
	for i := range req.Records {
		c.UploadAndReplaceImageURL(ctx, req.DocID, req.Records[i].Values)
	}

	// 构建请求URL
	urlStr := fmt.Sprintf("%s/cgi-bin/wedoc/smartsheet/update_records?access_token=%s", c.config.QiWeiDomain, accessToken)

	// 发送请求
	respBody, err := c.doRequest(ctx, http.MethodPost, urlStr, req)
	if err != nil {
		c.logger.Error("UpdateRecords CallApi err", "err", err, "reqbody", string(respBody))
		return nil, err
	}

	// 解析响应
	var response UpdateRecordsResponse
	if err := jsoniter.Unmarshal(respBody, &response); err != nil {
		c.logger.Error("UpdateRecords Unmarshal err", "err", err, "reqbody", string(respBody), "response", string(respBody))
		return nil, err
	}

	// 检查响应状态
	if response.ErrCode != 0 {
		c.logger.Error("Update records failed", "errCode", response.ErrCode, "errMsg", response.ErrMsg)
		if response.ErrCode == 42001 && ctx.Value(AccessTokenExpiredKey) == nil {
			// token失效，重新获取
			newCtx := context.WithValue(ctx, AccessTokenExpiredKey, 1)
			c.getAccessToken(newCtx)
		}
		return nil, fmt.Errorf("接口返回错误, errCode:%d, errMsg:%s", response.ErrCode, response.ErrMsg)
	}

	return &response, nil
}

// DeleteRecordsRequest 删除记录请求参数
type DeleteRecordsRequest struct {
	DocID     string   `json:"docid"`      // 文档ID，必填
	SheetID   string   `json:"sheet_id"`   // 表格ID，必填
	RecordIDs []string `json:"record_ids"` // 记录ID列表，必填
}

// DeleteRecordsResponse 删除记录响应数据
type DeleteRecordsResponse struct {
	ErrCode int    `json:"errcode"` // 错误码，0表示成功
	ErrMsg  string `json:"errmsg"`  // 错误信息
}

// DeleteRecords 删除记录
func (c *Client) DeleteRecords(ctx context.Context, req *DeleteRecordsRequest) (*DeleteRecordsResponse, error) {
	// 获取access token
	accessToken, err := c.getAccessToken(ctx)
	if err != nil {
		return nil, err
	}

	// 校验参数
	if len(req.RecordIDs) == 0 {
		return nil, fmt.Errorf("record IDs list is empty")
	}

	// ID去重
	recordIDsMap := make(map[string]bool, len(req.RecordIDs))
	newRecordIDs := make([]string, 0, len(recordIDsMap))
	for _, v := range req.RecordIDs {
		if _, ok := recordIDsMap[v]; !ok {
			recordIDsMap[v] = true
			newRecordIDs = append(newRecordIDs, v)
		}
	}
	// 更新记录ID列表
	req.RecordIDs = newRecordIDs

	// 构建请求URL
	urlStr := fmt.Sprintf("%s/cgi-bin/wedoc/smartsheet/delete_records?access_token=%s", c.config.QiWeiDomain, accessToken)

	// 发送请求
	respBody, err := c.doRequest(ctx, http.MethodPost, urlStr, req)
	if err != nil {
		return nil, err
	}

	// 解析响应
	var response DeleteRecordsResponse
	if err := jsoniter.Unmarshal(respBody, &response); err != nil {
		c.logger.Error("Unmarshal response error", "err", err, "response", string(respBody))
		return nil, err
	}

	// 检查响应状态
	if response.ErrCode != 0 {
		c.logger.Error("Delete records failed", "errCode", response.ErrCode, "errMsg", response.ErrMsg)
		if response.ErrCode == 42001 && ctx.Value(AccessTokenExpiredKey) == nil {
			// token失效，重新获取
			newCtx := context.WithValue(ctx, AccessTokenExpiredKey, 1)
			c.getAccessToken(newCtx)
		}
		return nil, fmt.Errorf("delete records failed: %s", response.ErrMsg)
	}

	return &response, nil
}

// GetDocBaseInfoResponse 获取文档基础信息响应
type GetDocBaseInfoResponse struct {
	ErrCode     int    `json:"errcode"` // 错误码，0表示成功
	ErrMsg      string `json:"errmsg"`  // 错误信息
	DocBaseInfo struct {
		DocID      string `json:"docid"`       // 文档ID
		DocName    string `json:"doc_name"`    // 文档名称
		CreateTime int64  `json:"create_time"` // 创建时间
		ModifyTime int64  `json:"modify_time"` // 修改时间
		DocType    int    `json:"doc_type"`    // 文档类型
	} `json:"doc_base_info"` // 文档基础信息
}

// GetDocBaseInfo 获取文档基础信息
func (c *Client) GetDocBaseInfo(ctx context.Context, docID string) (*GetDocBaseInfoResponse, error) {
	// 获取access token
	accessToken, err := c.getAccessToken(ctx)
	if err != nil {
		return nil, err
	}

	// 构建请求URL
	urlStr := fmt.Sprintf("%s/cgi-bin/wedoc/get_doc_base_info?access_token=%s", c.config.QiWeiDomain, accessToken)

	// 构建请求体
	req := map[string]string{
		"docid": docID,
	}

	// 发送请求
	respBody, err := c.doRequest(ctx, http.MethodPost, urlStr, req)
	if err != nil {
		return nil, err
	}

	// 解析响应
	var response GetDocBaseInfoResponse
	if err := jsoniter.Unmarshal(respBody, &response); err != nil {
		c.logger.Error("Unmarshal response error", "err", err, "response", string(respBody))
		return nil, err
	}

	// 检查响应状态
	if response.ErrCode != 0 {
		c.logger.Error("Get doc base info failed", "errCode", response.ErrCode, "errMsg", response.ErrMsg)
		if response.ErrCode == 42001 && ctx.Value(AccessTokenExpiredKey) == nil {
			// token失效，重新获取
			newCtx := context.WithValue(ctx, AccessTokenExpiredKey, 1)
			c.getAccessToken(newCtx)
		}
		return nil, fmt.Errorf("get doc base info failed: %s", response.ErrMsg)
	}

	return &response, nil
}

// UploadDocImageRequest 上传文档图片请求参数
type UploadDocImageRequest struct {
	DocID         string `json:"docid"`          // 文档ID，必填
	Base64Content string `json:"base64_content"` // base64编码的图片内容，必填
}

// UploadDocImageResponse 上传文档图片响应数据
type UploadDocImageResponse struct {
	ErrCode int    `json:"errcode"` // 错误码，0表示成功
	ErrMsg  string `json:"errmsg"`  // 错误信息
	URL     string `json:"url"`     // 图片URL
	Height  int    `json:"height"`  // 图片高度
	Width   int    `json:"width"`   // 图片宽度
	Size    int    `json:"size"`    // 图片大小，单位字节
}

// UploadWebDocImage 上传文档图片
func (c *Client) UploadWebDocImage(ctx context.Context, docID, base64Content string) (*UploadDocImageResponse, error) {
	// 获取access token
	accessToken, err := c.getAccessToken(ctx)
	if err != nil {
		return nil, err
	}

	// 构建请求URL
	urlStr := fmt.Sprintf("%s/cgi-bin/wedoc/image_upload?access_token=%s", c.config.QiWeiDomain, accessToken)

	// 构建请求体
	req := &UploadDocImageRequest{
		DocID:         docID,
		Base64Content: base64Content,
	}

	// 发送请求
	respBody, err := c.doRequest(ctx, http.MethodPost, urlStr, req)
	if err != nil {
		return nil, err
	}

	// 解析响应
	var response UploadDocImageResponse
	if err := jsoniter.Unmarshal(respBody, &response); err != nil {
		c.logger.Error("Unmarshal response error", "err", err, "response", string(respBody))
		return nil, err
	}

	// 检查响应状态
	if response.ErrCode != 0 {
		c.logger.Error("Upload doc image failed", "errCode", response.ErrCode, "errMsg", response.ErrMsg)
		if response.ErrCode == 42001 && ctx.Value(AccessTokenExpiredKey) == nil {
			// token失效，重新获取
			newCtx := context.WithValue(ctx, AccessTokenExpiredKey, 1)
			c.getAccessToken(newCtx)
		}
		return nil, fmt.Errorf("upload doc image failed: %s", response.ErrMsg)
	}

	return &response, nil
}

// UploadWebDocImageFromFile 从文件路径上传文档图片
func (c *Client) UploadWebDocImageFromFile(ctx context.Context, docID, filePath string) (*UploadDocImageResponse, error) {
	// 读取文件
	imageData, err := os.ReadFile(filePath)
	if err != nil {
		c.logger.Error("Read file error", "err", err, "filePath", filePath)
		return nil, fmt.Errorf("read file failed: %w", err)
	}

	// 将字节数据转换为base64
	base64Content := base64.StdEncoding.EncodeToString(imageData)

	// 上传图片
	return c.UploadWebDocImage(ctx, docID, base64Content)
}

// UploadWebDocImageFromURL 从URL下载并上传文档图片
func (c *Client) UploadWebDocImageFromURL(ctx context.Context, docID, imageURL string) (*UploadDocImageResponse, error) {
	// 下载图片
	resp, err := http.Get(imageURL)
	if err != nil {
		c.logger.Error("Download image error", "err", err, "imageURL", imageURL)
		return nil, fmt.Errorf("download image failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		c.logger.Error("Download image failed", "statusCode", resp.StatusCode, "imageURL", imageURL)
		return nil, fmt.Errorf("download image failed, status code: %d", resp.StatusCode)
	}

	// 读取图片数据
	imageData, err := io.ReadAll(resp.Body)
	if err != nil {
		c.logger.Error("Read image data error", "err", err, "imageURL", imageURL)
		return nil, fmt.Errorf("read image data failed: %w", err)
	}

	// 将字节数据转换为base64
	base64Content := base64.StdEncoding.EncodeToString(imageData)

	// 上传图片
	return c.UploadWebDocImage(ctx, docID, base64Content)
}

// CreateDocRequest 创建文档请求参数
type CreateDocRequest struct {
	SpaceID    string   `json:"spaceid,omitempty"`     // 空间spaceid
	FatherID   string   `json:"fatherid,omitempty"`    // 父目录fileid
	DocType    uint32   `json:"doc_type"`              // 文档类型, 3:文档 4:表格 10:智能表格
	DocName    string   `json:"doc_name"`              // 文档名字
	AdminUsers []string `json:"admin_users,omitempty"` // 文档管理员userid
}

// CreateDocResponse 创建文档响应数据
type CreateDocResponse struct {
	ErrCode int    `json:"errcode"` // 错误码，0表示成功
	ErrMsg  string `json:"errmsg"`  // 错误信息
	URL     string `json:"url"`     // 新建文档的访问链接
	DocID   string `json:"docid"`   // 新建文档的docid
}

// CreateDoc 创建文档
func (c *Client) CreateDoc(ctx context.Context, req *CreateDocRequest) (*CreateDocResponse, error) {
	// 获取access token
	accessToken, err := c.getAccessToken(ctx)
	if err != nil {
		return nil, err
	}

	// 构建请求URL
	urlStr := fmt.Sprintf("%s/cgi-bin/wedoc/create_doc?access_token=%s", c.config.QiWeiDomain, accessToken)

	// 发送请求
	respBody, err := c.doRequest(ctx, http.MethodPost, urlStr, req)
	if err != nil {
		return nil, err
	}

	// 解析响应
	var response CreateDocResponse
	if err := jsoniter.Unmarshal(respBody, &response); err != nil {
		c.logger.Error("Unmarshal response error", "err", err, "response", string(respBody))
		return nil, err
	}

	// 检查响应状态
	if response.ErrCode != 0 {
		c.logger.Error("Create doc failed", "errCode", response.ErrCode, "errMsg", response.ErrMsg)
		return nil, fmt.Errorf("create doc failed: %s", response.ErrMsg)
	}

	return &response, nil
}

// GetSheetRequest 查询子表请求参数
type GetSheetRequest struct {
	DocID            string `json:"docid"`               // 文档ID
	SheetID          string `json:"sheet_id,omitempty"`  // 指定子表ID查询
	NeedAllTypeSheet bool   `json:"need_all_type_sheet"` // 是否获取所有类型子表
}

// GetSheetResponse 查询子表响应数据
type GetSheetResponse struct {
	ErrCode   int         `json:"errcode"`    // 错误码，0表示成功
	ErrMsg    string      `json:"errmsg"`     // 错误信息
	SheetList []SheetInfo `json:"sheet_list"` // 子表列表
}

// SheetInfo 子表信息
type SheetInfo struct {
	SheetID   string `json:"sheet_id"`   // 子表ID
	Title     string `json:"title"`      // 子表名称
	IsVisible bool   `json:"is_visible"` // 子表是否可见
	Type      string `json:"type"`       // 子表类型
}

// GetSheet 查询子表
func (c *Client) GetSheet(ctx context.Context, req *GetSheetRequest) (*GetSheetResponse, error) {
	// 获取access token
	accessToken, err := c.getAccessToken(ctx)
	if err != nil {
		return nil, err
	}

	// 构建请求URL
	urlStr := fmt.Sprintf("%s/cgi-bin/wedoc/smartsheet/get_sheet?access_token=%s", c.config.QiWeiDomain, accessToken)

	// 发送请求
	respBody, err := c.doRequest(ctx, http.MethodPost, urlStr, req)
	if err != nil {
		return nil, err
	}

	// 解析响应
	var response GetSheetResponse
	if err := jsoniter.Unmarshal(respBody, &response); err != nil {
		c.logger.Error("Unmarshal response error", "err", err, "response", string(respBody))
		return nil, err
	}

	// 检查响应状态
	if response.ErrCode != 0 {
		c.logger.Error("Get sheet failed", "errCode", response.ErrCode, "errMsg", response.ErrMsg)
		return nil, fmt.Errorf("get sheet failed: %s", response.ErrMsg)
	}

	return &response, nil
}

// UploadAndReplaceImageURL 上传图片并替换记录中的图片URL
func (c *Client) UploadAndReplaceImageURL(ctx context.Context, docID string, checkData map[string]any) {
	// 遍历所有字段，自动检测图片字段
	for fieldName, value := range checkData {
		if value == nil {
			continue
		}

		// 检查是否为图片数组
		if imageArr, ok := value.([]CellImageValue); ok && len(imageArr) > 0 {
			updated := false
			for idx, img := range imageArr {
				if img.ID == "" {
					imageArr[idx].ID = GetFileNameFromUrl(img.ImageUrl)
				}
				if img.Title == "" {
					imageArr[idx].Title = GetFileNameFromUrl(img.ImageUrl)
				}
				// 检查是否需要上传：URL不为空且不是企微图片
				if img.ImageUrl != "" && !strings.Contains(img.ImageUrl, "qpic.cn") {
					qpicInfo, err := c.UploadWebDocImageFromURL(ctx, docID, img.ImageUrl)
					if err != nil {
						c.logger.Warn("UploadAndReplaceImageURL UploadWebDocImageFromURL: err", err, "imageURL", img.ImageUrl)
						continue
					}
					// 更新图片信息
					imageArr[idx].ImageUrl = qpicInfo.URL
					imageArr[idx].Height = int32(qpicInfo.Height)
					imageArr[idx].Width = int32(qpicInfo.Width)
					updated = true
				}
			}
			if updated {
				// 更新原字段，而不是硬编码的"封面"
				checkData[fieldName] = imageArr
			}
		} else if imgUrl, ok := value.(string); ok {
			// 检查是否为字符串图片URL
			// 检查是否需要上传：URL不为空且不是企微图片且是图片格式
			if imgUrl != "" && !strings.Contains(imgUrl, "qpic.cn") && isImageURL(imgUrl) {
				qpicInfo, err := c.UploadWebDocImageFromURL(ctx, docID, imgUrl)
				if err != nil {
					c.logger.Warn("UploadAndReplaceImageURL UploadWebDocImageFromURL: err", err, "imageURL", imgUrl)
					continue
				}
				// 更新为企微图片格式
				checkData[fieldName] = []CellImageValue{{
					ImageUrl: qpicInfo.URL,
					Height:   int32(qpicInfo.Height),
					Width:    int32(qpicInfo.Width),
				}}
			}
		} else if imgUrls, ok := value.([]string); ok {
			// 检查是否为字符串数组图片URL
			updated := false
			for idx, imgUrl := range imgUrls {
				// 检查是否需要上传：URL不为空且不是企微图片且是图片格式
				if imgUrl != "" && !strings.Contains(imgUrl, "qpic.cn") && isImageURL(imgUrl) {
					qpicInfo, err := c.UploadWebDocImageFromURL(ctx, docID, imgUrl)
					if err != nil {
						c.logger.Warn("UploadAndReplaceImageURL UploadWebDocImageFromURL: err", err, "imageURL", imgUrl)
						continue
					}
					// 更新URL
					imgUrls[idx] = qpicInfo.URL
					updated = true
				}
			}
			if updated {
				checkData[fieldName] = imgUrls
			}
		}
	}
}

// isImageURL 判断字符串是否为图片URL
func isImageURL(url string) bool {
	// 检查文件扩展名
	url = strings.ToLower(url)
	exts := []string{".jpg", ".jpeg", ".png", ".gif", ".bmp", ".webp", ".svg"}
	for _, ext := range exts {
		if strings.HasSuffix(url, ext) {
			return true
		}
	}
	return false
}
