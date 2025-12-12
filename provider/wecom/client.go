package wecom

import (
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	jsoniter "github.com/json-iterator/go"
	"github.com/stonehill-2345/go-aitable/internal/cache"
	"github.com/stonehill-2345/go-aitable/internal/errors"
	"github.com/stonehill-2345/go-aitable/internal/logger"
	"github.com/stonehill-2345/go-aitable/option"
)

// Client 企微智能表客户端
type Client struct {
	config         option.WeComConfig
	httpClient     *http.Client
	tokenCache     option.TokenCache
	logger         option.Logger
	authService    *AuthService
	jsoniterConfig jsoniter.API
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
		return nil, errors.NewParamError("appSecret is required")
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
	if config.Logger != nil {
		log = config.Logger
	} else {
		// 根据LoggerLevel创建日志实例，默认ERROR级别
		log = logger.NewDefaultLogger(logger.Level(config.LoggerLevel))
	}

	// 初始化Token缓存
	var tokenCache option.TokenCache
	tokenCache = cache.NewMemoryCache()
	if config.TokenCache != nil {
		tokenCache = config.TokenCache
	}

	// 初始化客户端
	c := &Client{
		config:         config,
		httpClient:     httpClient,
		tokenCache:     tokenCache,
		logger:         log,
		jsoniterConfig: jsoniter.ConfigCompatibleWithStandardLibrary,
	}

	// 初始化鉴权服务
	c.authService = NewAuthService(c, tokenCache)

	return c, nil
}

// getAccessToken 获取token
func (c *Client) getAccessToken(ctx context.Context) (string, error) {
	return c.authService.GetAccessToken(ctx)
}

// doRequest 发送HTTP请求
func (c *Client) doRequest(ctx context.Context, method, url string, body interface{}) ([]byte, error) {
	var reqBody []byte
	var err error

	// 序列化请求体
	if body != nil {
		reqBody, err = c.jsoniterConfig.Marshal(body)
		if err != nil {
			c.logger.Errorf("Marshal request body error", "err", err)
			return nil, errors.NewInternalError("marshal request body failed", err)
		}
	}

	// 构建请求
	req, err := http.NewRequest(method, url, strings.NewReader(string(reqBody)))
	if err != nil {
		c.logger.Errorf("Create request error", "err", err)
		return nil, errors.NewNetworkError("create request failed", err)
	}

	// 添加请求头
	req.Header.Set("Content-Type", "application/json")

	// 发送请求
	resp, err := c.httpClient.Do(req)
	if err != nil {
		c.logger.Errorf("Call API error", "err", err)
		return nil, errors.NewNetworkError("send request failed", err)
	}
	defer resp.Body.Close()

	// 读取响应
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		c.logger.Errorf("Read response error", "err", err)
		return nil, errors.NewNetworkError("read response failed", err)
	}

	// 检查HTTP状态码
	if resp.StatusCode != http.StatusOK {
		c.logger.Errorf("API returned non-200 status code",
			"status_code", resp.StatusCode,
			"url", url,
			"response", string(respBody))
		return nil, errors.NewAPIError(resp.StatusCode, string(respBody))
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
func (c *Client) GetRecords(ctx context.Context, req *GetRecordsRequest) (*GetRecordsResponse, error) {
	accessToken, err := c.getAccessToken(ctx)
	if err != nil {
		return nil, err
	}

	// 构建请求URL
	urlStr := fmt.Sprintf("%s/cgi-bin/wedoc/smartsheet/get_records?access_token=%s", c.config.QiWeiDomain, accessToken)
	c.logger.Infof("GetRecords req: %v", req)
	// 发送请求
	respBody, err := c.doRequest(ctx, http.MethodPost, urlStr, req)
	if err != nil {
		c.logger.Errorf("GetRecords CallApi err", "err", err)
		return nil, err
	}

	// 解析响应
	var response GetRecordsResponse
	if err := c.jsoniterConfig.Unmarshal(respBody, &response); err != nil {
		c.logger.Errorf("GetRecords Unmarshal err", "err", err, "response", string(respBody))
		return nil, errors.NewInternalError("unmarshal get records response failed", err)
	}

	// 检查响应状态
	if response.ErrCode != 0 {
		c.logger.Errorf("Get records failed", "errCode", response.ErrCode, "errMsg", response.ErrMsg)
		if response.ErrCode == 42001 && ctx.Value(AccessTokenExpiredKey) == nil {
			// token失效，重新获取
			newCtx := context.WithValue(ctx, AccessTokenExpiredKey, 1)
			c.getAccessToken(newCtx)
		}
		return nil, errors.NewAPIError(response.ErrCode, response.ErrMsg)
	}

	return &response, nil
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
		req.KeyType = KeyTypeFieldTitle
	}

	// 自动检测并处理图片字段
	for i := range req.Records {
		c.UploadAndReplaceImageURL(ctx, req.DocID, req.Records[i].Values)
	}
	c.logger.Infof("AddRecords req: %v", req)

	// 构建请求URL
	urlStr := fmt.Sprintf("%s/cgi-bin/wedoc/smartsheet/add_records?access_token=%s", c.config.QiWeiDomain, accessToken)

	// 发送请求
	respBody, err := c.doRequest(ctx, http.MethodPost, urlStr, req)
	if err != nil {
		c.logger.Errorf("AddRecords CallApi err", "err", err, "reqbody", string(respBody))
		return nil, err
	}

	// 解析响应
	var response AddRecordsResponse
	if err := c.jsoniterConfig.Unmarshal(respBody, &response); err != nil {
		c.logger.Errorf("AddRecords Unmarshal err", "err", err, "reqbody", string(respBody), "response", string(respBody))
		return nil, errors.NewInternalError("unmarshal add records response failed", err)
	}

	// 检查响应状态
	if response.ErrCode != 0 {
		c.logger.Errorf("Add records failed", "errCode", response.ErrCode, "errMsg", response.ErrMsg)
		if response.ErrCode == 42001 && ctx.Value(AccessTokenExpiredKey) == nil {
			// token失效，重新获取
			newCtx := context.WithValue(ctx, AccessTokenExpiredKey, 1)
			c.getAccessToken(newCtx)
		}
		return nil, errors.NewAPIError(response.ErrCode, response.ErrMsg)
	}

	return &response, nil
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
		req.KeyType = KeyTypeFieldTitle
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
		c.logger.Errorf("UpdateRecords CallApi err", "err", err, "reqbody", string(respBody))
		return nil, err
	}

	// 解析响应
	var response UpdateRecordsResponse
	if err := c.jsoniterConfig.Unmarshal(respBody, &response); err != nil {
		c.logger.Errorf("UpdateRecords Unmarshal err", "err", err, "reqbody", string(respBody), "response", string(respBody))
		return nil, errors.NewInternalError("unmarshal update records response failed", err)
	}

	// 检查响应状态
	if response.ErrCode != 0 {
		c.logger.Errorf("Update records failed", "errCode", response.ErrCode, "errMsg", response.ErrMsg)
		if response.ErrCode == 42001 && ctx.Value(AccessTokenExpiredKey) == nil {
			// token失效，重新获取
			newCtx := context.WithValue(ctx, AccessTokenExpiredKey, 1)
			c.getAccessToken(newCtx)
		}
		return nil, errors.NewAPIError(response.ErrCode, response.ErrMsg)
	}

	return &response, nil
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
		return nil, errors.NewParamError("record IDs list is empty")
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
	if err := c.jsoniterConfig.Unmarshal(respBody, &response); err != nil {
		c.logger.Errorf("Unmarshal response error", "err", err, "response", string(respBody))
		return nil, errors.NewInternalError("unmarshal delete records response failed", err)
	}

	// 检查响应状态
	if response.ErrCode != 0 {
		c.logger.Errorf("Delete records failed", "errCode", response.ErrCode, "errMsg", response.ErrMsg)
		if response.ErrCode == 42001 && ctx.Value(AccessTokenExpiredKey) == nil {
			// token失效，重新获取
			newCtx := context.WithValue(ctx, AccessTokenExpiredKey, 1)
			c.getAccessToken(newCtx)
		}
		return nil, errors.NewAPIError(response.ErrCode, response.ErrMsg)
	}

	return &response, nil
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
	if err := c.jsoniterConfig.Unmarshal(respBody, &response); err != nil {
		c.logger.Errorf("Unmarshal response error", "err", err, "response", string(respBody))
		return nil, errors.NewInternalError("unmarshal get doc base info response failed", err)
	}

	// 检查响应状态
	if response.ErrCode != 0 {
		c.logger.Errorf("Get doc base info failed", "errCode", response.ErrCode, "errMsg", response.ErrMsg)
		if response.ErrCode == 42001 && ctx.Value(AccessTokenExpiredKey) == nil {
			// token失效，重新获取
			newCtx := context.WithValue(ctx, AccessTokenExpiredKey, 1)
			c.getAccessToken(newCtx)
		}
		return nil, errors.NewAPIError(response.ErrCode, response.ErrMsg)
	}

	return &response, nil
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
	if err := c.jsoniterConfig.Unmarshal(respBody, &response); err != nil {
		c.logger.Errorf("Unmarshal response error", "err", err, "response", string(respBody))
		return nil, errors.NewInternalError("unmarshal upload doc image response failed", err)
	}

	// 检查响应状态
	if response.ErrCode != 0 {
		c.logger.Errorf("Upload doc image failed", "errCode", response.ErrCode, "errMsg", response.ErrMsg)
		if response.ErrCode == 42001 && ctx.Value(AccessTokenExpiredKey) == nil {
			// token失效，重新获取
			newCtx := context.WithValue(ctx, AccessTokenExpiredKey, 1)
			c.getAccessToken(newCtx)
		}
		return nil, errors.NewAPIError(response.ErrCode, response.ErrMsg)
	}

	return &response, nil
}

// UploadWebDocImageFromFile 从文件路径上传文档图片
func (c *Client) UploadWebDocImageFromFile(ctx context.Context, docID, filePath string) (*UploadDocImageResponse, error) {
	// 读取文件
	imageData, err := os.ReadFile(filePath)
	if err != nil {
		c.logger.Errorf("Read file error", "err", err, "filePath", filePath)
		return nil, errors.NewInternalError("read file failed", err)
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
		c.logger.Errorf("Download image error", "err", err, "imageURL", imageURL)
		return nil, errors.NewNetworkError("download image failed", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		c.logger.Errorf("Download image failed", "statusCode", resp.StatusCode, "imageURL", imageURL)
		return nil, errors.NewNetworkError("download image failed", nil)
	}

	// 读取图片数据
	imageData, err := io.ReadAll(resp.Body)
	if err != nil {
		c.logger.Errorf("Read image data error", "err", err, "imageURL", imageURL)
		return nil, errors.NewInternalError("read image data failed", err)
	}

	// 将字节数据转换为base64
	base64Content := base64.StdEncoding.EncodeToString(imageData)

	// 上传图片
	return c.UploadWebDocImage(ctx, docID, base64Content)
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
	if err := c.jsoniterConfig.Unmarshal(respBody, &response); err != nil {
		c.logger.Errorf("Unmarshal response error", "err", err, "response", string(respBody))
		return nil, errors.NewInternalError("unmarshal create doc response failed", err)
	}

	// 检查响应状态
	if response.ErrCode != 0 {
		c.logger.Errorf("Create doc failed", "errCode", response.ErrCode, "errMsg", response.ErrMsg)
		return nil, errors.NewAPIError(response.ErrCode, response.ErrMsg)
	}

	return &response, nil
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
	if err := c.jsoniterConfig.Unmarshal(respBody, &response); err != nil {
		c.logger.Errorf("Unmarshal response error", "err", err, "response", string(respBody))
		return nil, errors.NewInternalError("unmarshal get sheet response failed", err)
	}

	// 检查响应状态
	if response.ErrCode != 0 {
		c.logger.Errorf("Get sheet failed", "errCode", response.ErrCode, "errMsg", response.ErrMsg)
		return nil, errors.NewAPIError(response.ErrCode, response.ErrMsg)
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
						c.logger.Warnf("UploadAndReplaceImageURL UploadWebDocImageFromURL: err", err, "imageURL", img.ImageUrl)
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
					c.logger.Warnf("UploadAndReplaceImageURL UploadWebDocImageFromURL: err", err, "imageURL", imgUrl)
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
						c.logger.Warnf("UploadAndReplaceImageURL UploadWebDocImageFromURL: err", err, "imageURL", imgUrl)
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
