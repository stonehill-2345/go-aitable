package option

import (
	"time"

	"github.com/redis/go-redis/v9"
)

type Config interface {
	GetDefaultConfig(corpID, appSecret string)
}

// WeComConfig 企微配置
type WeComConfig struct {
	CorpID      string                // 企业ID
	AppSecret   string                // 应用密钥
	QiWeiDomain string                // 企微域名
	RedisClient redis.UniversalClient // Redis客户端
	Timeout     time.Duration         // HTTP超时时间
	Debug       bool                  // 是否开启调试模式
	Logger      Logger                // 日志接口
	LoggerLevel LoggerLevel           // 日志级别
	HTTPClient  HTTPClient            // 自定义HTTP客户端
	TokenCache  TokenCache            // Token缓存接口
}

// FeiShuConfig 飞书配置
type FeiShuConfig struct {
	AppID        string        // 应用ID
	AppSecret    string        // 应用密钥
	FeiShuDomain string        // 飞书域名
	Timeout      time.Duration // HTTP超时时间
	Debug        bool          // 是否开启调试模式
	Logger       Logger        // 日志接口
	LoggerLevel  LoggerLevel   // 日志级别
	HTTPClient   HTTPClient    // 自定义HTTP客户端
	TokenCache   TokenCache    // Token缓存接口
}

// DingTalkConfig 钉钉配置
type DingTalkConfig struct {
	AppKey         string        // 应用密钥
	AppSecret      string        // 应用密钥
	DingTalkDomain string        // 钉钉域名
	Timeout        time.Duration // HTTP超时时间
	Debug          bool          // 是否开启调试模式
	Logger         Logger        // 日志接口
	LoggerLevel    LoggerLevel   // 日志级别
	HTTPClient     HTTPClient    // 自定义HTTP客户端
	TokenCache     TokenCache    // Token缓存接口
}

func (c *WeComConfig) GetDefaultConfig(corpID, appSecret string) {
	c.CorpID = corpID
	c.AppSecret = appSecret
	c.LoggerLevel = LoggerLevelError
}

func (c *FeiShuConfig) GetDefaultConfig(appID, appSecret string) {
	c.AppID = appID
	c.AppSecret = appSecret
	c.LoggerLevel = LoggerLevelError
}

func (c *DingTalkConfig) GetDefaultConfig(appKey, appSecret string) {
	c.AppKey = appKey
	c.AppSecret = appSecret
	c.LoggerLevel = LoggerLevelError
}
