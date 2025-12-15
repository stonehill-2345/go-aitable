package option

import (
	"context"
	"net/http"
	"time"

	"github.com/stonehill-2345/go-aitable/core"
)

// DefaultHTTPClient 全局默认HTTP客户端，配置了连接池参数
var DefaultHTTPClient = &http.Client{
	Timeout: 15 * time.Second,
	Transport: &http.Transport{
		MaxIdleConns:        100,
		MaxConnsPerHost:     20,
		MaxIdleConnsPerHost: 10,
		IdleConnTimeout:     90 * time.Second,
		TLSHandshakeTimeout: 10 * time.Second,
	},
}

// LoggerLevel 日志级别类型
type LoggerLevel int

// 日志级别常量
const (
	// LoggerLevelDebug 调试级别
	LoggerLevelDebug LoggerLevel = iota
	// LoggerLevelInfo 信息级别
	LoggerLevelInfo
	// LoggerLevelWarn 警告级别
	LoggerLevelWarn
	// LoggerLevelError 错误级别
	LoggerLevelError
	// LoggerLevelFatal 致命级别
	LoggerLevelFatal
)

// Options 泛型客户端选项
type Options struct {
	Platform core.Platform // 平台类型
	Config   Config
}

// Option 配置选项函数类型
type Option func(*Options)

// Logger 日志接口
type Logger interface {
	Debugf(msg string, args ...any)
	Infof(msg string, args ...any)
	Warnf(msg string, args ...any)
	Errorf(msg string, args ...any)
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
func WithPlatform(platform core.Platform) Option {
	return func(o *Options) {
		o.Platform = platform
	}
}

// WithWeComAuth 设置企微认证信息
func WithWeComAuth(corpID, appSecret string) Option {
	var config = &WeComConfig{}
	config.GetDefaultConfig(corpID, appSecret)
	return func(o *Options) {
		o.Platform = core.PlatformWeCom
		o.Config = config
	}
}

// WithFeiShuAuth 设置飞书认证信息
func WithFeiShuAuth(appID, appSecret string) Option {
	var config = &FeiShuConfig{}
	config.GetDefaultConfig(appID, appSecret)
	return func(o *Options) {
		o.Platform = core.PlatformFeishu
		o.Config = config
	}
}

// WithDingTalkAuth 设置钉钉认证信息
func WithDingTalkAuth(appKey, appSecret string) Option {
	var config = &DingTalkConfig{}
	config.GetDefaultConfig(appKey, appSecret)
	return func(o *Options) {
		o.Platform = core.PlatformDingTalk
		o.Config = config
	}
}

// WithWeComConfig 设置完整企微配置
func WithWeComConfig(config *WeComConfig) Option {
	return func(o *Options) {
		o.Platform = core.PlatformWeCom
		o.Config = config
	}
}

// WithFeiShuConfig 设置完整飞书配置
func WithFeiShuConfig(config *FeiShuConfig) Option {
	return func(o *Options) {
		o.Platform = core.PlatformFeishu
		o.Config = config
	}
}

// WithDingTalkConfig 设置完整钉钉配置
func WithDingTalkConfig(config *DingTalkConfig) Option {
	return func(o *Options) {
		o.Platform = core.PlatformDingTalk
		o.Config = config
	}
}

// WithTimeout 设置HTTP超时时间
func WithTimeout(timeout time.Duration) Option {
	return func(o *Options) {
		switch cfg := o.Config.(type) {
		case *WeComConfig:
			cfg.Timeout = timeout
			o.Config = cfg
		case *FeiShuConfig:
			cfg.Timeout = timeout
			o.Config = cfg
		case *DingTalkConfig:
			cfg.Timeout = timeout
			o.Config = cfg
		}
	}
}

// WithDebug 设置调试模式
func WithDebug(debug bool) Option {
	return func(o *Options) {
		switch cfg := o.Config.(type) {
		case *WeComConfig:
			cfg.Debug = debug
			cfg.LoggerLevel = LoggerLevelDebug
			o.Config = cfg
		case *FeiShuConfig:
			cfg.Debug = debug
			cfg.LoggerLevel = LoggerLevelDebug
			o.Config = cfg
		case *DingTalkConfig:
			cfg.Debug = debug
			cfg.LoggerLevel = LoggerLevelDebug
			o.Config = cfg
		}
	}
}

// WithLogger 设置日志接口
func WithLogger(logger Logger) Option {
	return func(o *Options) {
		switch cfg := o.Config.(type) {
		case *WeComConfig:
			cfg.Logger = logger
			o.Config = cfg
		case *FeiShuConfig:
			cfg.Logger = logger
			o.Config = cfg
		case *DingTalkConfig:
			cfg.Logger = logger
			o.Config = cfg
		}
	}
}

// WithLoggerLevel 设置日志级别
func WithLoggerLevel(level LoggerLevel) Option {
	return func(o *Options) {
		switch cfg := o.Config.(type) {
		case *WeComConfig:
			cfg.LoggerLevel = level
			o.Config = cfg
		case *FeiShuConfig:
			cfg.LoggerLevel = level
			o.Config = cfg
		case *DingTalkConfig:
			cfg.LoggerLevel = level
			o.Config = cfg
		}
	}
}

// WithHTTPClient 设置自定义HTTP客户端
func WithHTTPClient(httpClient HTTPClient) Option {
	return func(o *Options) {
		switch cfg := o.Config.(type) {
		case *WeComConfig:
			cfg.HTTPClient = httpClient
			o.Config = cfg
		case *FeiShuConfig:
			cfg.HTTPClient = httpClient
			o.Config = cfg
		case *DingTalkConfig:
			cfg.HTTPClient = httpClient
			o.Config = cfg
		}
	}
}

// WithTokenCache 设置Token缓存接口
func WithTokenCache(tokenCache TokenCache) Option {
	return func(o *Options) {
		switch cfg := o.Config.(type) {
		case *WeComConfig:
			cfg.TokenCache = tokenCache
			o.Config = cfg
		case *FeiShuConfig:
			cfg.TokenCache = tokenCache
			o.Config = cfg
		case *DingTalkConfig:
			cfg.TokenCache = tokenCache
			o.Config = cfg
		}
	}
}

// RecordOption 记录操作选项类型
// type RecordOption func(*RecordOptions)

// RecordOptions 记录操作选项
type RecordOptions struct {
	PageSize     int
	PageNum      int
	Filter       string
	ViewID       string
	UpdateFields []string // 更新字段（零值也更新，否则更新所有字段，零值不更新）
}

// Validate 验证选项的有效性
func (o *Options) Validate() error {
	if o.Platform == "" {
		return core.NewError(core.ErrCodeInvalidParams, "platform required")
	}

	// 检查配置类型是否与平台匹配
	switch o.Platform {
	case core.PlatformWeCom:
		if _, ok := o.Config.(*WeComConfig); !ok {
			return core.NewError(core.ErrCodeInvalidParams, "wecom config required for wecom platform")
		}
	case core.PlatformFeishu:
		if _, ok := o.Config.(*FeiShuConfig); !ok {
			return core.NewError(core.ErrCodeInvalidParams, "feishu config required for feishu platform")
		}
	case core.PlatformDingTalk:
		if _, ok := o.Config.(*DingTalkConfig); !ok {
			return core.NewError(core.ErrCodeInvalidParams, "dingtalk config required for dingtalk platform")
		}
	default:
		return core.NewError(core.ErrCodeInvalidParams, "unsupported platform")
	}

	return nil
}

// ValidateRecordOptions 验证记录操作选项的有效性并设置默认值
func ValidateRecordOptions(opts *RecordOptions) {
	// 设置默认值
	if opts.PageSize <= 0 {
		opts.PageSize = 50
	}
	if opts.PageNum <= 0 {
		opts.PageNum = 1
	}
}
