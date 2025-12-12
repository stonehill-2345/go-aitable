package dingtalk

import (
	"context"
	"fmt"
	"io"
	"net/http"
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

// Client 钉钉AI表格客户端
type Client struct {
	config     option.DingTalkConfig
	httpClient *http.Client
	tokenCache option.TokenCache
	logger     option.Logger
}

// NewClient 创建钉钉AI表格客户端
func NewClient(config option.DingTalkConfig) (*Client, error) {
	// 设置默认值
	if config.DingTalkDomain == "" {
		config.DingTalkDomain = "https://oapi.dingtalk.com"
	}
	if config.Timeout == 0 {
		config.Timeout = 15 * time.Second
	}

	// 验证必填配置
	if config.AppKey == "" || config.AppSecret == "" {
		return nil, fmt.Errorf("appKey and appSecret are required")
	}

	// 初始化HTTP客户端
	httpClient := &http.Client{
		Timeout: config.Timeout,
	}

	// 如果提供了自定义HTTP客户端，则使用自定义客户端
	if config.HTTPClient != nil {
		if c, ok := config.HTTPClient.(*http.Client); ok {
			httpClient = c
		}
	}

	// 初始化日志
	var log option.Logger
	if config.Logger != nil {
		log = config.Logger
	} else {
		// 根据LoggerLevel创建日志实例，如果没有设置则根据Debug字段决定
		if config.LoggerLevel > 0 {
			log = logger.NewDefaultLogger(logger.Level(config.LoggerLevel))
		} else if config.Debug {
			log = logger.NewDefaultLogger(logger.DEBUG)
		} else {
			log = logger.NewDefaultLogger(logger.ERROR) // 默认级别为ERROR
		}
	}

	// 初始化Token缓存
	var tokenCache option.TokenCache
	tokenCache = cache.NewMemoryCache()
	if config.TokenCache != nil {
		tokenCache = config.TokenCache
	}

	return &Client{
		config:     config,
		httpClient: httpClient,
		tokenCache: tokenCache,
		logger:     log,
	}, nil
}

// RecordServiceImpl 泛型记录服务实现
type RecordServiceImpl[T model.BusinessModel] struct {
	client    *Client
	converter *generic.GenericConverter[*model.StandardRecord, Record, T]
	fieldMap  map[string]string
}

// NewRecordService 创建泛型记录服务实例
func NewRecordService[T model.BusinessModel](client *Client) api.RecordService[T] {
	// 默认字段映射
	fieldMap := make(map[string]string)

	return &RecordServiceImpl[T]{
		client:    client,
		converter: generic.NewGenericConverter[*model.StandardRecord, Record, T](fieldMap),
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

// doRequest 发送HTTP请求
func (c *Client) doRequest(ctx context.Context, method, url string, body interface{}) ([]byte, error) {
	var reqBody []byte
	var err error

	// 序列化请求体
	if body != nil {
		reqBody, err = jsoniter.Marshal(body)
		if err != nil {
			c.logger.Errorf("Marshal request body error", "err", err)
			return nil, err
		}
	}

	// 构建请求
	req, err := http.NewRequest(method, url, strings.NewReader(string(reqBody)))
	if err != nil {
		c.logger.Errorf("Create request error", "err", err)
		return nil, err
	}

	// 添加请求头
	req.Header.Set("Content-Type", "application/json")

	// 发送请求
	resp, err := c.httpClient.Do(req)
	if err != nil {
		c.logger.Errorf("Call API error", "err", err)
		return nil, err
	}
	defer resp.Body.Close()

	// 读取响应
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		c.logger.Errorf("Read response error", "err", err)
		return nil, err
	}

	// 检查HTTP状态码
	if resp.StatusCode != http.StatusOK {
		c.logger.Errorf("API returned non-200 status code",
			"status_code", resp.StatusCode,
			"url", url,
			"response", string(respBody))
		return nil, fmt.Errorf("api request failed with status code %d: %s", resp.StatusCode, string(respBody))
	}

	// 调试日志
	if c.config.Debug {
		c.logger.Debugf("API Request",
			"method", method,
			"url", url,
			"request", string(reqBody),
			"response", string(respBody),
		)
	}

	return respBody, nil
}

// GetRecords 查询记录
func (s *RecordServiceImpl[T]) GetRecords(ctx context.Context, req *api.GetRecordsRequest) (*api.GetRecordsResponse[T], error) {
	// 钉钉AI表格API实现
	return nil, fmt.Errorf("GetRecords not implemented for dingtalk")
}

// CreateRecords 创建记录
func (s *RecordServiceImpl[T]) CreateRecords(ctx context.Context, req *api.CreateRecordsRequest[T]) (*api.CreateRecordsResponse, error) {
	// 钉钉AI表格API实现
	return nil, fmt.Errorf("CreateRecords not implemented for dingtalk")
}

// UpdateRecords 更新记录
func (s *RecordServiceImpl[T]) UpdateRecords(ctx context.Context, req *api.UpdateRecordsRequest[T], options ...api.RecordOptions) error {
	// 钉钉AI表格API实现
	return fmt.Errorf("UpdateRecords not implemented for dingtalk")
}

// DeleteRecords 删除记录
func (s *RecordServiceImpl[T]) DeleteRecords(ctx context.Context, req *api.DeleteRecordsRequest) error {
	// 钉钉AI表格API实现
	return fmt.Errorf("DeleteRecords not implemented for dingtalk")
}

// CreateTable 创建表格
func (s *TableServiceImpl) CreateTable(ctx context.Context, req *api.CreateTableRequest) (*api.CreateTableResponse, error) {
	// 钉钉AI表格API实现
	return nil, fmt.Errorf("CreateTable not implemented for dingtalk")
}

// GetSheets 查询子表
func (s *TableServiceImpl) GetSheets(ctx context.Context, req *api.GetSheetsRequest) (*api.GetSheetsResponse, error) {
	// 钉钉AI表格API实现
	return nil, fmt.Errorf("GetSheets not implemented for dingtalk")
}

// Record 钉钉记录模型
type Record struct {
	RecordID   string                 `json:"record_id"`   // 记录ID
	CreateTime string                 `json:"create_time"` // 创建时间
	UpdateTime string                 `json:"update_time"` // 更新时间
	Values     map[string]interface{} `json:"values"`      // 单元格值
}

// GetRecordID 获取记录ID
func (r Record) GetRecordID() string {
	return r.RecordID
}

// SetRecordID 设置记录ID
func (r Record) SetRecordID(id string) {
	r.RecordID = id
}

// IsBusinessModel 空方法，仅用于约束
func (r Record) IsBusinessModel() {}

// TokenResponse 授权Token响应结构体
type TokenResponse struct {
	Errcode     int    `json:"errcode"`      // 0 表示OK
	Errmsg      string `json:"errmsg"`       // 描述信息
	AccessToken string `json:"access_token"` // 访问令牌
	ExpiresIn   int    `json:"expires_in"`   // 过期时间
}
