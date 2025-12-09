package wecom

import (
	"context"
	"crypto/md5"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"sort"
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

// Client 企微智能表客户端
type Client struct {
	config       option.WeComConfig
	httpClient   *http.Client
	tokenCache   option.TokenCache
	logger       option.Logger
	appSecretMap map[string]string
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
	if config.AppKey == "" {
		return nil, fmt.Errorf("appKey is required")
	}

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
		config:       config,
		httpClient:   httpClient,
		tokenCache:   tokenCache,
		logger:       log,
		appSecretMap: make(map[string]string),
	}

	// 添加默认应用密钥
	c.appSecretMap[config.AppKey] = config.AppSecret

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
func (s *TableServiceImpl) CreateTable(ctx context.Context, docName string, docType int, adminUsers []string) (*api.CreateTableResponse, error) {
	// 构建请求
	req := &CreateDocRequest{
		DocType:    uint32(docType),
		DocName:    docName,
		AdminUsers: adminUsers,
	}

	// 调用API创建文档
	resp, err := s.client.CreateDoc(ctx, req)
	if err != nil {
		return nil, err
	}

	return &api.CreateTableResponse{
		DocID: resp.DocID,
		URL:   resp.URL,
	}, nil
}

// GetSheets 查询子表
func (s *TableServiceImpl) GetSheets(ctx context.Context, docID string, sheetID string, needAllTypeSheet bool) ([]api.SheetInfo, error) {
	// 构建请求
	req := &GetSheetRequest{
		DocID:            docID,
		SheetID:          sheetID,
		NeedAllTypeSheet: needAllTypeSheet,
	}

	// 调用API查询子表
	resp, err := s.client.GetSheet(ctx, req)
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

	return apiSheetInfos, nil
}

// GetRecords 获取记录列表
func (s *RecordServiceImpl[T]) GetRecords(ctx context.Context, tableID string, opts ...api.RecordOption) ([]T, int64, error) {
	// 处理选项
	options := &api.RecordOptions{}
	for _, opt := range opts {
		opt(options)
	}

	// 解析tableID（假设格式为 docid_sheetid）
	parts := strings.Split(tableID, "_")
	if len(parts) != 2 {
		return nil, 0, fmt.Errorf("invalid tableID format, expected docid_sheetid")
	}
	docID := parts[0]
	sheetID := parts[1]

	// 构建企微请求
	req := &GetRecordsRequest{
		DocID:   docID,
		SheetID: sheetID,
		ViewID:  options.ViewID,
		Offset:  options.PageNum * options.PageSize,
		Limit:   options.PageSize,
	}

	// 调用企微API
	resp, err := s.client.GetRecords(ctx, req)
	if err != nil {
		return nil, 0, err
	}

	// 转换为标准模型
	standardRecords := make([]*model.StandardRecord, 0, len(resp.Records))
	for _, record := range resp.Records {
		// 转换企微记录到标准记录
		standardRecord, err := s.convertWeComRecordToStandard(record)
		if err != nil {
			return nil, 0, err
		}
		standardRecords = append(standardRecords, &standardRecord)
	}

	// 转换为业务模型
	businessRecords := make([]T, 0, len(standardRecords))
	for _, standard := range standardRecords {
		business, err := s.converter.StandardToBusiness(standard)
		if err != nil {
			return nil, 0, err
		}
		businessRecords = append(businessRecords, business)
	}

	return businessRecords, int64(resp.Total), nil
}

// CreateRecords 创建记录
func (s *RecordServiceImpl[T]) CreateRecords(ctx context.Context, tableID string, records []T) ([]string, error) {
	// 转换业务模型到标准模型
	standardRecords := make([]*model.StandardRecord, 0, len(records))
	for _, record := range records {
		standard, err := s.converter.BusinessToStandard(record)
		if err != nil {
			return nil, err
		}
		standardRecords = append(standardRecords, standard)
	}

	// 转换为企微请求
	wecomRecords := make([]struct {
		Values map[string][]CellTextValue `json:"values"`
	}, 0, len(standardRecords))
	for _, standard := range standardRecords {
		wecomRecord := struct {
			Values map[string][]CellTextValue `json:"values"`
		}{
			Values: make(map[string][]CellTextValue),
		}
		// 转换标准值到企微值
		for field, value := range standard.Values {
			wecomRecord.Values[field] = []CellTextValue{
				{
					Type: "text",
					Text: fmt.Sprintf("%v", value),
				},
			}
		}
		wecomRecords = append(wecomRecords, wecomRecord)
	}

	// 解析tableID
	parts := strings.Split(tableID, "_")
	if len(parts) != 2 {
		return nil, fmt.Errorf("invalid tableID format, expected docid_sheetid")
	}
	docID := parts[0]
	sheetID := parts[1]

	// 构建请求
	req := &AddRecordsRequest{
		DocID:   docID,
		SheetID: sheetID,
		Records: wecomRecords,
	}

	// 调用企微API
	resp, err := s.client.AddRecords(ctx, req)
	if err != nil {
		return nil, err
	}

	// 提取记录ID
	recordIDs := make([]string, 0, len(resp.Records))
	for _, record := range resp.Records {
		recordIDs = append(recordIDs, record.RecordID)
	}

	return recordIDs, nil
}

// UpdateRecords 更新记录
func (s *RecordServiceImpl[T]) UpdateRecords(ctx context.Context, tableID string, records []T) error {
	// 转换业务模型到标准模型
	standardRecords := make([]*model.StandardRecord, 0, len(records))
	for _, record := range records {
		standard, err := s.converter.BusinessToStandard(record)
		if err != nil {
			return err
		}
		standardRecords = append(standardRecords, standard)
	}

	// 转换为企微请求
	wecomRecords := make([]struct {
		RecordID string                     `json:"record_id"`
		Values   map[string][]CellTextValue `json:"values"`
	}, 0, len(standardRecords))
	for _, standard := range standardRecords {
		wecomRecord := struct {
			RecordID string                     `json:"record_id"`
			Values   map[string][]CellTextValue `json:"values"`
		}{
			RecordID: standard.GetRecordID(),
			Values:   make(map[string][]CellTextValue),
		}
		// 转换标准值到企微值
		for field, value := range standard.Values {
			wecomRecord.Values[field] = []CellTextValue{
				{
					Type: "text",
					Text: fmt.Sprintf("%v", value),
				},
			}
		}
		wecomRecords = append(wecomRecords, wecomRecord)
	}

	// 解析tableID
	parts := strings.Split(tableID, "_")
	if len(parts) != 2 {
		return fmt.Errorf("invalid tableID format, expected docid_sheetid")
	}
	docID := parts[0]
	sheetID := parts[1]

	// 构建请求
	req := &UpdateRecordsRequest{
		DocID:   docID,
		SheetID: sheetID,
		Records: wecomRecords,
	}

	// 调用企微API
	_, err := s.client.UpdateRecords(ctx, req)
	return err
}

// DeleteRecords 删除记录
func (s *RecordServiceImpl[T]) DeleteRecords(ctx context.Context, tableID string, records []T) error {
	// 提取记录ID
	recordIDs := make([]string, 0, len(records))
	for _, record := range records {
		recordIDs = append(recordIDs, record.GetRecordID())
	}

	// 解析tableID
	parts := strings.Split(tableID, "_")
	if len(parts) != 2 {
		return fmt.Errorf("invalid tableID format, expected docid_sheetid")
	}
	docID := parts[0]
	sheetID := parts[1]

	// 构建请求
	req := &DeleteRecordsRequest{
		DocID:     docID,
		SheetID:   sheetID,
		RecordIDs: recordIDs,
	}

	// 调用企微API
	_, err := s.client.DeleteRecords(ctx, req)
	return err
}

// BatchGetByField 批量根据字段获取记录
func (s *RecordServiceImpl[T]) BatchGetByField(ctx context.Context, tableID string, fieldName string, values []string) ([]T, error) {
	// TODO: 实现批量查询功能
	return nil, fmt.Errorf("BatchGetByField not implemented")
}

// convertWeComRecordToStandard 转换企微记录到标准记录
func (s *RecordServiceImpl[T]) convertWeComRecordToStandard(record Record) (model.StandardRecord, error) {
	// 解析时间
	createTime, _ := time.Parse(time.RFC3339, record.CreateTime)
	updateTime, _ := time.Parse(time.RFC3339, record.UpdateTime)

	// 转换值
	values := make(map[string]interface{})
	for field, cellValues := range record.Values {
		if len(cellValues) > 0 {
			values[field] = cellValues[0].Text
		}
	}

	return model.StandardRecord{
		RecordID:   record.RecordID,
		Values:     values,
		CreateTime: createTime,
		UpdateTime: updateTime,
	}, nil
}

// TokenResponse 授权Token响应结构体
type TokenResponse struct {
	Code    int    `json:"code"`    // 200 表示OK
	Message string `json:"message"` // 描述信息
	Data    string `json:"data"`    // 授权token
}

// getAccessToken 获取token
func (c *Client) getAccessToken(ctx context.Context, useCache bool) (string, error) {
	var (
		appKey    = c.config.AppKey
		appSecret = c.config.AppSecret
		timestamp = fmt.Sprintf("%d", time.Now().Unix())
	)

	// 生成缓存键
	cacheKey := fmt.Sprintf("qywesmartsheet:access_token:%s", appKey)

	// 尝试从缓存获取
	if useCache {
		token, err := c.tokenCache.Get(ctx, cacheKey)
		if err == nil && token != "" {
			return token, nil
		}
	}

	// 生成签名
	yfztWeComDomain := "https://wecom-jump.stonehill-tech.com"
	urlStr := fmt.Sprintf("%s/accessToken?appKey=%s&timestamp=%s", yfztWeComDomain, appKey, timestamp)
	u, _ := url.Parse(urlStr)
	queryParams, _ := url.ParseQuery(u.RawQuery)
	signKey := generateSignature(queryParams, appSecret)

	// 构建请求
	req, err := http.NewRequest(http.MethodGet, urlStr, nil)
	if err != nil {
		c.logger.Error("Create request error", "err", err)
		return "", err
	}

	// 添加请求头
	req.Header.Set("x-sign", signKey)

	// 发送请求
	resp, err := c.httpClient.Do(req)
	if err != nil {
		c.logger.Error("Call API error", "err", err)
		return "", err
	}
	defer resp.Body.Close()

	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		c.logger.Error("Read response error", "err", err)
		return "", err
	}

	// 解析响应
	var response TokenResponse
	if err := jsoniter.Unmarshal(body, &response); err != nil {
		c.logger.Error("Unmarshal response error", "err", err, "response", string(body))
		return "", err
	}

	// 检查响应状态
	if response.Code != 200 || response.Data == "" {
		c.logger.Error("Get access token failed", "code", response.Code, "message", response.Message)
		return "", fmt.Errorf("get access token failed: %s", response.Message)
	}

	// 缓存token，有效期2小时，提前10分钟刷新
	if err := c.tokenCache.Set(ctx, cacheKey, response.Data, 110*time.Minute); err != nil {
		c.logger.Warn("Cache token failed", "err", err)
	}

	return response.Data, nil
}

// generateSignature 生成签名
func generateSignature(queryParams map[string][]string, appSecret string) string {
	var keys []string

	for k := range queryParams {
		keys = append(keys, k)
	}

	sort.Strings(keys)

	var paramStr string
	for i, k := range keys {
		if i == 0 {
			paramStr += k + "=" + strings.Join(queryParams[k], ",")
		} else {
			paramStr += "&" + k + "=" + strings.Join(queryParams[k], ",")
		}
	}

	signStr := paramStr + appSecret
	hash := md5.Sum([]byte(signStr))
	signature := hex.EncodeToString(hash[:])
	return signature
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
	RecordID    string                     `json:"record_id"`    // 记录ID
	CreateTime  string                     `json:"create_time"`  // 创建时间
	UpdateTime  string                     `json:"update_time"`  // 更新时间
	Values      map[string][]CellTextValue `json:"values"`       // 单元格值
	CreatorName string                     `json:"creator_name"` // 创建者姓名
	UpdaterName string                     `json:"updater_name"` // 更新者姓名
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
	// 获取access token
	accessToken, err := c.getAccessToken(ctx, true)
	if err != nil {
		return nil, err
	}

	// 构建请求URL
	urlStr := fmt.Sprintf("%s/cgi-bin/wedoc/smartsheet/get_records?access_token=%s", c.config.QiWeiDomain, accessToken)

	// 发送请求
	respBody, err := c.doRequest(ctx, http.MethodPost, urlStr, req)
	if err != nil {
		return nil, err
	}

	// 解析响应
	var response GetRecordsResponse
	if err := jsoniter.Unmarshal(respBody, &response); err != nil {
		c.logger.Error("Unmarshal response error", "err", err, "response", string(respBody))
		return nil, err
	}

	// 检查响应状态
	if response.ErrCode != 0 {
		c.logger.Error("Get records failed", "errCode", response.ErrCode, "errMsg", response.ErrMsg)
		if response.ErrCode == 40014 {
			// token失效，重新获取
			c.getAccessToken(ctx, false)
		}
		return nil, fmt.Errorf("get records failed: %s", response.ErrMsg)
	}

	return &response, nil
}

// AddRecordsRequest 新增记录请求参数
type AddRecordsRequest struct {
	DocID   string `json:"docid"`    // 文档ID，必填
	SheetID string `json:"sheet_id"` // 表格ID，必填
	KeyType string `json:"key_type"` // 键类型，必填，使用 CELL_VALUE_KEY_TYPE_FIELD_TITLE（key用字段标题表示）CELL_VALUE_KEY_TYPE_FIELD_ID	（key用字段ID表示）
	Records []struct {
		Values map[string][]CellTextValue `json:"values"` // 单元格值，必填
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
	accessToken, err := c.getAccessToken(ctx, true)
	if err != nil {
		return nil, err
	}

	// 设置默认值
	req.KeyType = "CELL_VALUE_KEY_TYPE_FIELD_TITLE"

	// 构建请求URL
	urlStr := fmt.Sprintf("%s/cgi-bin/wedoc/smartsheet/add_records?access_token=%s", c.config.QiWeiDomain, accessToken)

	// 发送请求
	respBody, err := c.doRequest(ctx, http.MethodPost, urlStr, req)
	if err != nil {
		return nil, err
	}

	// 解析响应
	var response AddRecordsResponse
	if err := jsoniter.Unmarshal(respBody, &response); err != nil {
		c.logger.Error("Unmarshal response error", "err", err, "response", string(respBody))
		return nil, err
	}

	// 检查响应状态
	if response.ErrCode != 0 {
		c.logger.Error("Add records failed", "errCode", response.ErrCode, "errMsg", response.ErrMsg)
		if response.ErrCode == 40014 {
			// token失效，重新获取
			c.getAccessToken(ctx, false)
		}
		return nil, fmt.Errorf("add records failed: %s", response.ErrMsg)
	}

	return &response, nil
}

// UpdateRecordsRequest 更新记录请求参数
type UpdateRecordsRequest struct {
	DocID   string `json:"docid"`    // 文档ID，必填
	SheetID string `json:"sheet_id"` // 表格ID，必填
	KeyType string `json:"key_type"` // 键类型，必填，使用 CELL_VALUE_KEY_TYPE_FIELD_TITLE（key用字段标题表示）CELL_VALUE_KEY_TYPE_FIELD_ID	（key用字段ID表示）
	Records []struct {
		RecordID string                     `json:"record_id"` // 记录ID，必填
		Values   map[string][]CellTextValue `json:"values"`    // 单元格值，必填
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
	accessToken, err := c.getAccessToken(ctx, true)
	if err != nil {
		return nil, err
	}

	// 设置默认值
	req.KeyType = "CELL_VALUE_KEY_TYPE_FIELD_TITLE"

	// 构建请求URL
	urlStr := fmt.Sprintf("%s/cgi-bin/wedoc/smartsheet/update_records?access_token=%s", c.config.QiWeiDomain, accessToken)

	// 发送请求
	respBody, err := c.doRequest(ctx, http.MethodPost, urlStr, req)
	if err != nil {
		return nil, err
	}

	// 解析响应
	var response UpdateRecordsResponse
	if err := jsoniter.Unmarshal(respBody, &response); err != nil {
		c.logger.Error("Unmarshal response error", "err", err, "response", string(respBody))
		return nil, err
	}

	// 检查响应状态
	if response.ErrCode != 0 {
		c.logger.Error("Update records failed", "errCode", response.ErrCode, "errMsg", response.ErrMsg)
		if response.ErrCode == 40014 {
			// token失效，重新获取
			c.getAccessToken(ctx, false)
		}
		return nil, fmt.Errorf("update records failed: %s", response.ErrMsg)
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
	accessToken, err := c.getAccessToken(ctx, true)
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
		if response.ErrCode == 40014 {
			// token失效，重新获取
			c.getAccessToken(ctx, false)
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
	accessToken, err := c.getAccessToken(ctx, true)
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
		if response.ErrCode == 40014 {
			// token失效，重新获取
			c.getAccessToken(ctx, false)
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
	accessToken, err := c.getAccessToken(ctx, true)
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
		if response.ErrCode == 40014 {
			// token失效，重新获取
			c.getAccessToken(ctx, false)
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
	accessToken, err := c.getAccessToken(ctx, true)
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
	accessToken, err := c.getAccessToken(ctx, true)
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
