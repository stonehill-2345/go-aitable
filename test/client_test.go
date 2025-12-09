package test

import (
	"context"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/stonehill-2345/go-aitable"
	"github.com/stonehill-2345/go-aitable/option"
	"github.com/stretchr/testify/assert"
)

func TestNewClient(t *testing.T) {
	ctx := context.Background()
	// 测试创建企微智能表客户端
	c, err := aitable.NewClient[option.WeComConfig](ctx,
		option.WithPlatform(option.PlatformWeCom),
		option.WithWeComAuth("corp_id", "app-wpzm", "zb4iex732fl4x7va149a1o8pc0688nf1"),
	)
	assert.NoError(t, err)
	assert.NotNil(t, c)
}

func TestNewClientWithFeiShuConfig(t *testing.T) {
	ctx := context.Background()
	// 测试创建飞书客户端
	c, err := aitable.NewClient[option.FeiShuConfig](ctx,
		option.WithPlatform(option.PlatformFeishu),
		option.WithFeiShuAuth("app_id", "app_secret"),
	)
	assert.NoError(t, err)
	assert.NotNil(t, c)
}

func TestNewClientWithDingTalkConfig(t *testing.T) {
	ctx := context.Background()
	// 测试创建钉钉客户端
	c, err := aitable.NewClient[option.DingTalkConfig](ctx,
		option.WithPlatform(option.PlatformDingTalk),
		option.WithDingTalkAuth("app_key", "app_secret"),
	)
	assert.NoError(t, err)
	assert.NotNil(t, c)
}

// TestModel 测试业务模型
type TestModel struct {
	RecordID string `json:"record_id" name:"记录ID"`
	Name     string `json:"name" name:"名称"`
}

// 实现BusinessModel约束
func (m *TestModel) GetRecordID() string   { return m.RecordID }
func (m *TestModel) SetRecordID(id string) { m.RecordID = id }
func (m *TestModel) IsBusinessModel()      {}

func TestGetRecordService(t *testing.T) {
	ctx := context.Background()
	// 创建客户端
	client, err := aitable.NewClient[option.WeComConfig](ctx,
		option.WithPlatform(option.PlatformWeCom),
		option.WithWeComAuth("corp_id", "app_key", "app_secret"),
	)
	assert.NoError(t, err)
	assert.NotNil(t, client)

	// 获取泛型记录服务
	service, err := aitable.GetRecordService[*TestModel](client)
	assert.NoError(t, err)
	assert.NotNil(t, service)
}

// 使用redis实现一个TokenCache
type RedisTokenCache struct {
	client redis.UniversalClient
}

func (r *RedisTokenCache) Get(ctx context.Context, key string) (string, error) {
	return r.client.Get(ctx, key).Result()
}

func (r *RedisTokenCache) Set(ctx context.Context, key string, value string, expiration time.Duration) error {
	return r.client.Set(ctx, key, value, expiration).Err()
}

func (r *RedisTokenCache) Delete(ctx context.Context, key string) error {
	return r.client.Del(ctx, key).Err()
}

func TestGetTableService(t *testing.T) {
	ctx := context.Background()
	// 创建客户端
	client, err := aitable.NewClient[option.WeComConfig](ctx,
		option.WithPlatform(option.PlatformWeCom),
		option.WithWeComAuth("corp_id", "app_key", "app_secret"),
	)
	assert.NoError(t, err)
	assert.NotNil(t, client)

	// 获取表格服务
	tableService, err := aitable.GetTableService(client)
	assert.NoError(t, err)
	assert.NotNil(t, tableService)
}
