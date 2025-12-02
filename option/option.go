package option

import (
	"context"
	"net/http"
	"time"

	"github.com/redis/go-redis/v9"
)

// Config 客户端配置
type Config struct {
	CorpID       string                 // 企业ID
	AppKey       string                 // 应用密钥
	AppSecret    string                 // 应用密钥
	QiWeiDomain  string                 // 企微域名
	RedisClient  redis.UniversalClient  // Redis客户端
	Timeout      time.Duration          // HTTP超时时间
	Debug        bool                   // 是否开启调试模式
	Logger       Logger                 // 日志接口
	HTTPClient   HTTPClient             // 自定义HTTP客户端
	TokenCache   TokenCache             // Token缓存接口
}

// Option 配置选项函数类型
type Option func(*Config)

// Logger 日志接口
type Logger interface {
	Debug(msg string, args ...any)
	Info(msg string, args ...any)
	Warn(msg string, args ...any)
	Error(msg string, args ...any)
}

// HTTPClient HTTP客户端接口
type HTTPClient interface {
	Do(req *http.Request) (*http.Response, error)
}

// TokenCache Token缓存接口
type TokenCache interface {
	Get(ctx context.Context, key string) (string, error)
	Set(ctx context.Context, key string, value string, expiration time.Duration) error
	Delete(ctx context.Context, key string) error
}

// WithCorpID 设置企业ID
func WithCorpID(corpID string) Option {
	return func(c *Config) {
		c.CorpID = corpID
	}
}

// WithAppKey 设置应用密钥
func WithAppKey(appKey string) Option {
	return func(c *Config) {
		c.AppKey = appKey
	}
}

// WithAppSecret 设置应用密钥
func WithAppSecret(appSecret string) Option {
	return func(c *Config) {
		c.AppSecret = appSecret
	}
}

// WithQiWeiDomain 设置企微域名
func WithQiWeiDomain(domain string) Option {
	return func(c *Config) {
		c.QiWeiDomain = domain
	}
}

// WithRedisClient 设置Redis客户端
func WithRedisClient(redisClient redis.UniversalClient) Option {
	return func(c *Config) {
		c.RedisClient = redisClient
	}
}

// WithTimeout 设置HTTP超时时间
func WithTimeout(timeout time.Duration) Option {
	return func(c *Config) {
		c.Timeout = timeout
	}
}

// WithDebug 设置调试模式
func WithDebug(debug bool) Option {
	return func(c *Config) {
		c.Debug = debug
	}
}

// WithLogger 设置日志接口
func WithLogger(logger Logger) Option {
	return func(c *Config) {
		c.Logger = logger
	}
}

// WithHTTPClient 设置自定义HTTP客户端
func WithHTTPClient(httpClient HTTPClient) Option {
	return func(c *Config) {
		c.HTTPClient = httpClient
	}
}

// WithTokenCache 设置Token缓存接口
func WithTokenCache(tokenCache TokenCache) Option {
	return func(c *Config) {
		c.TokenCache = tokenCache
	}
}