package wecom

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/stonehill-2345/go-aitable/core/option"
	"github.com/stonehill-2345/go-aitable/internal/errors"
)

// AccessTokenExpiredKey Token失效标记
var AccessTokenExpiredKey = struct{}{}

// GetAccessTokenResponse 获取AccessToken响应
type GetAccessTokenResponse struct {
	ErrorCode    int    `json:"errcode"`
	ErrorMessage string `json:"errmsg"`
	AccessToken  string `json:"access_token"`
	ExpiresIn    int64  `json:"expires_in"`
}

// AuthService 鉴权服务
type AuthService struct {
	client *Client
	cache  option.TokenCache
}

// NewAuthService 创建鉴权服务
func NewAuthService(client *Client, cache option.TokenCache) *AuthService {
	return &AuthService{
		client: client,
		cache:  cache,
	}
}

// GetAccessToken 获取access token
func (s *AuthService) GetAccessToken(ctx context.Context) (string, error) {
	// 生成缓存键
	cacheKey := fmt.Sprintf("qywesmartsheet:access_token:%s", s.client.config.AppSecret)

	if ctx.Value(AccessTokenExpiredKey) == nil {
		// 尝试从缓存获取
		token, err := s.cache.Get(ctx, cacheKey)
		if err == nil && token != "" {
			s.client.logger.Debugf("get accessToken from cache success, cacheKey: %s, token: %s", cacheKey, token)
			return token, nil
		}
	}

	// 从企微API获取token
	getAccessTokenUrl := fmt.Sprintf("%s/cgi-bin/gettoken?corpid=%s&corpsecret=%s",
		strings.TrimSuffix(s.client.config.QiWeiDomain, "/"), s.client.config.CorpID, s.client.config.AppSecret)

	resp, err := s.client.httpClient.Get(getAccessTokenUrl)
	if err != nil {
		return "", errors.NewNetworkError("get access token failed", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return "", errors.NewAPIError(resp.StatusCode, "get access token failed")
	}

	var response GetAccessTokenResponse
	if err := s.client.jsoniterConfig.NewDecoder(resp.Body).Decode(&response); err != nil {
		return "", errors.NewInternalError("decode access token response failed", err)
	}

	if response.ErrorCode != 0 {
		return "", errors.NewAPIError(response.ErrorCode, response.ErrorMessage)
	}

	// 缓存token
	if err := s.cache.Set(ctx, cacheKey, response.AccessToken, time.Duration(response.ExpiresIn)*time.Second); err != nil {
		s.client.logger.Errorf("Cache token failed", "err", err)
	} else {
		s.client.logger.Debugf("Cache token success, cacheKey: %s, expiresIn: %d", cacheKey, response.ExpiresIn)
	}

	return response.AccessToken, nil
}
