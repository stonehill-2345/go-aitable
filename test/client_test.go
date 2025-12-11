package test

import (
	"context"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/stonehill-2345/go-aitable"
	"github.com/stonehill-2345/go-aitable/api"
	"github.com/stonehill-2345/go-aitable/model"
	"github.com/stonehill-2345/go-aitable/option"
	"github.com/stretchr/testify/assert"
)

func TestNewClient(t *testing.T) {
	ctx := context.Background()
	// 测试创建企微智能表客户端
	c, err := aitable.NewClient(ctx,
		option.WithPlatform(option.PlatformWeCom),
		option.WithWeComAuth("corp_id", "zb4iex732fl4x7va149a1o8pc0688nf1"),
	)
	assert.NoError(t, err)
	assert.NotNil(t, c)
}

func TestNewClientWithFeiShuConfig(t *testing.T) {
	ctx := context.Background()
	// 测试创建飞书客户端
	c, err := aitable.NewClient(ctx,
		option.WithPlatform(option.PlatformFeishu),
		option.WithFeiShuAuth("app_id", "app_secret"),
	)
	assert.NoError(t, err)
	assert.NotNil(t, c)
}

func TestNewClientWithDingTalkConfig(t *testing.T) {
	ctx := context.Background()
	// 测试创建钉钉客户端
	c, err := aitable.NewClient(ctx,
		option.WithPlatform(option.PlatformDingTalk),
		option.WithDingTalkAuth("app_key", "app_secret"),
	)
	assert.NoError(t, err)
	assert.NotNil(t, c)
}

// TestModel 测试业务模型
type TestModel struct {
	RecordID  string             `json:"record_id"`                                               // 智能表行ID
	UserID    float64            `json:"uid" name:"用户ID" type:"number" sort:"idx1_desc_true"`     // 用户ID
	UserName  string             `json:"user_name" name:"用户名" type:"text"`                        // 用户名
	AvatarURL []model.ImageValue `json:"avatar_url" name:"头像" type:"image"`                       // 用户头像
	Gender    string             `json:"gender" name:"性别" type:"option"`                          // 性别, 选项: 男,女,未知
	Age       float64            `json:"age" name:"年龄" type:"number"`                             // 年龄
	Hobby     []string           `json:"hobby" name:"爱好" type:"option"`                           // 爱好, 选项: 篮球,足球,跑步
	DataTime  time.Time          `json:"data_time" name:"录入日期" type:"date" sort:"idx2_desc_true"` // 日期
	Remark    string             `json:"remark" name:"备注" type:"text"`                            // 备注
}

// 实现BusinessModel约束
func (m *TestModel) GetRecordID() string   { return m.RecordID }
func (m *TestModel) SetRecordID(id string) { m.RecordID = id }
func (m *TestModel) IsBusinessModel()      {}

func TestGetRecordService(t *testing.T) {
	ctx := context.Background()
	// 创建客户端
	client, err := aitable.NewClient(ctx,
		option.WithPlatform(option.PlatformWeCom),
		option.WithWeComAuth("corp_id", "app_secret"),
	)
	assert.NoError(t, err)
	assert.NotNil(t, client)

	// 获取泛型记录服务
	service, err := client.GetRecordService()
	assert.NoError(t, err)
	assert.NotNil(t, service)

	// 测试创建GetRecordsRequest
	getReq := &api.GetRecordsRequest{
		DocID:   "test_doc_id",
		SheetID: "test_sheet_id",
		Options: &api.RecordOptions{
			PageSize: 10,
			PageNum:  1,
		},
	}
	assert.NotNil(t, getReq)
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
	client, err := aitable.NewClient(ctx,
		option.WithPlatform(option.PlatformWeCom),
		option.WithWeComAuth("corp_id", "app_secret"),
	)
	assert.NoError(t, err)
	assert.NotNil(t, client)

	// 获取表格服务
	tableService, err := client.GetTableService()
	assert.NoError(t, err)
	assert.NotNil(t, tableService)

	// 测试创建CreateTableRequest
	createTableReq := &api.CreateTableRequest{
		DocName:    "test_table_name",
		DocType:    10,
		AdminUsers: []string{"zhangsan", "lisi"},
	}
	assert.NotNil(t, createTableReq)

	// 测试创建GetSheetsRequest
	getSheetsReq := &api.GetSheetsRequest{
		DocID:            "test_doc_id",
		SheetID:          "test_sheet_id",
		NeedAllTypeSheet: true,
	}
	assert.NotNil(t, getSheetsReq)
}

func TestGetGenericRecordService(t *testing.T) {
	ctx := context.Background()

	// 测试获取泛型记录服务
	genericService, err := aitable.GetGenericRecordService[*TestModel](ctx,
		option.WithPlatform(option.PlatformWeCom),
		option.WithWeComAuth("corp_id", "app_secret"),
	)
	assert.NoError(t, err)
	assert.NotNil(t, genericService)
}

func TestClientWithAllOptions(t *testing.T) {
	ctx := context.Background()

	// 测试使用所有配置选项创建客户端
	c, err := aitable.NewClient(ctx,
		option.WithPlatform(option.PlatformWeCom),
		option.WithWeComAuth("corp_id", "app_secret"),
		option.WithDebug(true),
		option.WithTimeout(30*time.Second),
	)
	assert.NoError(t, err)
	assert.NotNil(t, c)
}

func TestFeiShuGetRecordService(t *testing.T) {
	ctx := context.Background()
	// 创建飞书客户端
	client, err := aitable.NewClient(ctx,
		option.WithPlatform(option.PlatformFeishu),
		option.WithFeiShuAuth("app_id", "app_secret"),
	)
	assert.NoError(t, err)
	assert.NotNil(t, client)

	// 飞书服务尚未实现，预期会返回错误
	service, err := client.GetRecordService()
	assert.Error(t, err)
	assert.Nil(t, service)
	assert.Contains(t, err.Error(), "feishu platform not implemented")
}

func TestDingTalkGetRecordService(t *testing.T) {
	ctx := context.Background()
	// 创建钉钉客户端
	client, err := aitable.NewClient(ctx,
		option.WithPlatform(option.PlatformDingTalk),
		option.WithDingTalkAuth("app_key", "app_secret"),
	)
	assert.NoError(t, err)
	assert.NotNil(t, client)

	// 钉钉服务尚未实现，预期会返回错误
	service, err := client.GetRecordService()
	assert.Error(t, err)
	assert.Nil(t, service)
	assert.Contains(t, err.Error(), "dingtalk platform not implemented")
}

func TestFeiShuGetGenericRecordService(t *testing.T) {
	ctx := context.Background()

	// 飞书服务尚未实现，预期会返回错误
	genericService, err := aitable.GetGenericRecordService[*TestModel](ctx,
		option.WithPlatform(option.PlatformFeishu),
		option.WithFeiShuAuth("app_id", "app_secret"),
	)
	assert.Error(t, err)
	assert.Nil(t, genericService)
	assert.Contains(t, err.Error(), "feishu platform not implemented")
}

func TestDingTalkGetGenericRecordService(t *testing.T) {
	ctx := context.Background()

	// 钉钉服务尚未实现，预期会返回错误
	genericService, err := aitable.GetGenericRecordService[*TestModel](ctx,
		option.WithPlatform(option.PlatformDingTalk),
		option.WithDingTalkAuth("app_key", "app_secret"),
	)
	assert.Error(t, err)
	assert.Nil(t, genericService)
	assert.Contains(t, err.Error(), "dingtalk platform not implemented")
}

func TestGetRecordServiceFromClient(t *testing.T) {
	ctx := context.Background()

	// 创建客户端
	client, err := aitable.NewClient(ctx,
		option.WithPlatform(option.PlatformWeCom),
		option.WithWeComAuth("corp_id", "app_secret"),
	)
	assert.NoError(t, err)
	assert.NotNil(t, client)

	// 测试从现有客户端获取泛型记录服务
	genericService, err := aitable.GetRecordServiceFromClient[*TestModel](client)
	assert.NoError(t, err)
	assert.NotNil(t, genericService)
}
