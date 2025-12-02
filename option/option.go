package option

import (
	"context"
	"net/http"
	"time"

	"github.com/redis/go-redis/v9"
)

// WeComConfig 企微配置
type WeComConfig struct {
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

// FeiShuConfig 飞书配置
type FeiShuConfig struct {
	AppID        string                 // 应用ID
	AppSecret    string                 // 应用密钥
	FeiShuDomain string                 // 飞书域名
	RedisClient  redis.UniversalClient  // Redis客户端
	Timeout      time.Duration          // HTTP超时时间
	Debug        bool                   // 是否开启调试模式
	Logger       Logger                 // 日志接口
	HTTPClient   HTTPClient             // 自定义HTTP客户端
	TokenCache   TokenCache             // Token缓存接口
}

// DingTalkConfig 钉钉配置
type DingTalkConfig struct {
	AppKey       string                 // 应用密钥
	AppSecret    string                 // 应用密钥
	DingTalkDomain string               // 钉钉域名
	RedisClient  redis.UniversalClient  // Redis客户端
	Timeout      time.Duration          // HTTP超时时间
	Debug        bool                   // 是否开启调试模式
	Logger       Logger                 // 日志接口
	HTTPClient   HTTPClient             // 自定义HTTP客户端
	TokenCache   TokenCache             // Token缓存接口
}

// Platform 平台类型字符串
type Platform string

// 平台常量
const (
	PlatformWeCom    Platform = "wecom"
	PlatformFeishu   Platform = "feishu"
	PlatformDingTalk Platform = "dingtalk"
)

// Options 泛型客户端选项
type Options struct {
	Platform Platform // 平台类型
	Config   any      // 泛型配置
}

// Option 配置选项函数类型
type Option func(*Options)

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

// WithPlatform 设置平台类型
func WithPlatform(platform Platform) Option {
	return func(o *Options) {
		o.Platform = platform
	}
}

// WithWeComAuth 设置企微认证信息
func WithWeComAuth(corpID, appKey, appSecret string) Option {
	return func(o *Options) {
		o.Platform = PlatformWeCom
		o.Config = WeComConfig{
			CorpID:    corpID,
			AppKey:    appKey,
			AppSecret: appSecret,
		}
	}
}

// WithFeiShuAuth 设置飞书认证信息
func WithFeiShuAuth(appID, appSecret string) Option {
	return func(o *Options) {
		o.Platform = PlatformFeishu
		o.Config = FeiShuConfig{
			AppID:     appID,
			AppSecret: appSecret,
		}
	}
}

// WithDingTalkAuth 设置钉钉认证信息
func WithDingTalkAuth(appKey, appSecret string) Option {
	return func(o *Options) {
		o.Platform = PlatformDingTalk
		o.Config = DingTalkConfig{
			AppKey:    appKey,
			AppSecret: appSecret,
		}
	}
}

// WithWeComConfig 设置完整企微配置
func WithWeComConfig(config WeComConfig) Option {
	return func(o *Options) {
		o.Platform = PlatformWeCom
		o.Config = config
	}
}

// WithFeiShuConfig 设置完整飞书配置
func WithFeiShuConfig(config FeiShuConfig) Option {
	return func(o *Options) {
		o.Platform = PlatformFeishu
		o.Config = config
	}
}

// WithDingTalkConfig 设置完整钉钉配置
func WithDingTalkConfig(config DingTalkConfig) Option {
	return func(o *Options) {
		o.Platform = PlatformDingTalk
		o.Config = config
	}
}

// WithTimeout 设置HTTP超时时间
func WithTimeout(timeout time.Duration) Option {
	return func(o *Options) {
		switch cfg := o.Config.(type) {
		case WeComConfig:
			cfg.Timeout = timeout
			o.Config = cfg
		case FeiShuConfig:
			cfg.Timeout = timeout
			o.Config = cfg
		case DingTalkConfig:
			cfg.Timeout = timeout
			o.Config = cfg
		}
	}
}

// WithDebug 设置调试模式
func WithDebug(debug bool) Option {
	return func(o *Options) {
		switch cfg := o.Config.(type) {
		case WeComConfig:
			cfg.Debug = debug
			o.Config = cfg
		case FeiShuConfig:
			cfg.Debug = debug
			o.Config = cfg
		case DingTalkConfig:
			cfg.Debug = debug
			o.Config = cfg
		}
	}
}

// WithLogger 设置日志接口
func WithLogger(logger Logger) Option {
	return func(o *Options) {
		switch cfg := o.Config.(type) {
		case WeComConfig:
			cfg.Logger = logger
			o.Config = cfg
		case FeiShuConfig:
			cfg.Logger = logger
			o.Config = cfg
		case DingTalkConfig:
			cfg.Logger = logger
			o.Config = cfg
		}
	}
}

// WithHTTPClient 设置自定义HTTP客户端
func WithHTTPClient(httpClient HTTPClient) Option {
	return func(o *Options) {
		switch cfg := o.Config.(type) {
		case WeComConfig:
			cfg.HTTPClient = httpClient
			o.Config = cfg
		case FeiShuConfig:
			cfg.HTTPClient = httpClient
			o.Config = cfg
		case DingTalkConfig:
			cfg.HTTPClient = httpClient
			o.Config = cfg
		}
	}
}

// WithTokenCache 设置Token缓存接口
func WithTokenCache(tokenCache TokenCache) Option {
	return func(o *Options) {
		switch cfg := o.Config.(type) {
		case WeComConfig:
			cfg.TokenCache = tokenCache
			o.Config = cfg
		case FeiShuConfig:
			cfg.TokenCache = tokenCache
			o.Config = cfg
		case DingTalkConfig:
			cfg.TokenCache = tokenCache
			o.Config = cfg
		}
	}
}