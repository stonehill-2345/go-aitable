package test

import (
	"context"
	"fmt"
	"testing"
	"time"

	jsoniter "github.com/json-iterator/go"
	"github.com/redis/go-redis/v9"
	"github.com/stonehill-2345/go-aitable"
	"github.com/stonehill-2345/go-aitable/core"
	"github.com/stonehill-2345/go-aitable/core/option"
	"github.com/stretchr/testify/assert"
)

// TestModel 测试业务模型
type TestModel struct {
	RecordID  string            `json:"record_id"`                                               // 智能表行ID
	UserID    float64           `json:"uid" name:"用户ID" type:"number" sort:"idx1_desc_true"`     // 用户ID
	UserName  string            `json:"user_name" name:"用户名" type:"text"`                        // 用户名
	AvatarURL []core.ImageValue `json:"avatar_url" name:"头像" type:"image"`                       // 用户头像
	Gender    string            `json:"gender" name:"性别" type:"option"`                          // 性别, 选项: 男,女,未知
	Age       float64           `json:"age" name:"年龄" type:"number"`                             // 年龄
	Hobby     []string          `json:"hobby" name:"爱好" type:"option"`                           // 爱好, 选项: 篮球,足球,跑步
	DataTime  time.Time         `json:"data_time" name:"录入日期" type:"date" sort:"idx2_desc_true"` // 日期
	Remark    string            `json:"remark" name:"备注" type:"text"`                            // 备注
}

// 实现BusinessModel约束
func (m *TestModel) GetRecordID() string   { return m.RecordID }
func (m *TestModel) SetRecordID(id string) { m.RecordID = id }
func (m *TestModel) IsBusinessModel()      {}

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

func TestNewWeComClient(t *testing.T) {
	ctx := context.Background()
	// 测试创建企微智能表客户端
	c, err := aitable.NewClient(ctx,
		option.WithPlatform(option.PlatformWeCom),
		option.WithWeComAuth("corp_id", "secretKey"),
	)
	assert.NoError(t, err)
	assert.NotNil(t, c)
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
	createTableReq := &core.CreateTableRequest{
		DocName:    "test_table_name",
		DocType:    10,
		AdminUsers: []string{"zhangsan", "lisi"},
	}
	assert.NotNil(t, createTableReq)

	// 测试创建GetSheetsRequest
	getSheetsReq := &core.GetSheetsRequest{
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

func TestWecomCreateTable(t *testing.T) {
	ctx := context.Background()
	// 创建客户端
	client, err := aitable.NewClient(ctx,
		option.WithPlatform(option.PlatformWeCom),
		option.WithWeComAuth("corpID", "secretKey"),
		option.WithTokenCache(&RedisTokenCache{
			client: redis.NewClient(&redis.Options{
				Addr:     "localhost:3306",
				Password: "rc_redis",
				DB:       2,
			}),
		}),
	)
	assert.NoError(t, err)
	assert.NotNil(t, client)

	// 获取表格服务
	tableService, err := client.GetTableService()
	if err != nil {
		t.Fatalf("Failed to get table service: %v", err)
	}
	resp, err := tableService.CreateTable(ctx, &core.CreateTableRequest{
		DocName:    "test_table",
		DocType:    10,
		AdminUsers: []string{"QianNengWu"},
	})
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.NotNil(t, resp.TableInfo)
	// 打印创建的表格信息
	fmt.Printf("Created Table: DocID=%s, URL=%s\n", resp.TableInfo.DocID, resp.TableInfo.URL)
}

func TestWecomGetTable(t *testing.T) {
	ctx := context.Background()
	// 创建客户端
	client, err := aitable.NewClient(ctx,
		option.WithPlatform(option.PlatformWeCom),
		option.WithWeComAuth("corpID", "secretKey"),
		option.WithTokenCache(&RedisTokenCache{
			client: redis.NewClient(&redis.Options{
				Addr:     "localhost:3306",
				Password: "rc_redis",
				DB:       2,
			}),
		}),
	)
	assert.NoError(t, err)
	assert.NotNil(t, client)

	// 获取表格服务
	tableService, err := client.GetTableService()
	if err != nil {
		t.Fatalf("Failed to get table service: %v", err)
	}
	resp, err := tableService.GetSheets(ctx, &core.GetSheetsRequest{
		DocID:            "docidxxxx",
		SheetID:          "",
		NeedAllTypeSheet: true,
	})
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	// 打印获取的表格信息
	respStr, _ := jsoniter.MarshalToString(resp)
	fmt.Printf("Get Table: %s\n", respStr)
}

func TestWecomCreateRecords(t *testing.T) {
	ctx := context.Background()
	// 创建客户端
	client, err := aitable.NewClient(ctx,
		option.WithPlatform(option.PlatformWeCom),
		option.WithWeComAuth("corpID", "secret"),
		option.WithTokenCache(&RedisTokenCache{
			client: redis.NewClient(&redis.Options{
				Addr:     "localhost:3306",
				Password: "rc_redis",
				DB:       2,
			}),
		}),
		option.WithLoggerLevel(option.LoggerLevelInfo),
	)
	assert.NoError(t, err)
	assert.NotNil(t, client)

	// 获取泛型记录服务，使用TestModel类型
	service, err := aitable.GetRecordServiceFromClient[*TestModel](client)
	if err != nil {
		t.Fatalf("Failed to get record service: %v", err)
	}

	testRecord := &TestModel{
		UserID:    1001,
		UserName:  "张三",
		Gender:    "男",
		Hobby:     []string{"篮球", "足球"},
		Age:       30,
		AvatarURL: []core.ImageValue{{URL: "https://lf-flow-web-cdn.doubao.com/obj/flow-doubao/doubao/chat/static/image/logo-icon-white-bg.72df0b1a.png"}},
		DataTime:  time.Now(),
		Remark:    "这个用户很有才华2",
	}

	resp, err := service.CreateRecords(ctx, &core.CreateRecordsRequest[*TestModel]{
		DocID:   "docidxxxx",
		SheetID: "q979lj",
		Records: []*TestModel{testRecord, testRecord},
	})
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	// 打印获取的表格字段信息
	respStr, _ := jsoniter.MarshalToString(resp)
	fmt.Printf("Get Table Fields: %s\n", respStr)
}

func TestWecomGetRecords(t *testing.T) {
	ctx := context.Background()
	// 创建客户端
	client, err := aitable.NewClient(ctx,
		option.WithPlatform(option.PlatformWeCom),
		option.WithWeComAuth("corpID", "secretKey"),
		option.WithTokenCache(&RedisTokenCache{
			client: redis.NewClient(&redis.Options{
				Addr:     "localhost:3306",
				Password: "rc_redis",
				DB:       2,
			}),
		}),
		option.WithLoggerLevel(option.LoggerLevelInfo),
	)
	assert.NoError(t, err)
	assert.NotNil(t, client)

	// 获取记录服务
	service, err := aitable.GetRecordServiceFromClient[*TestModel](client)
	if err != nil {
		t.Fatalf("Failed to get record service: %v", err)
	}
	resp, err := service.GetRecords(ctx, &core.GetRecordsRequest{
		DocID:   "do'ci'd",
		SheetID: "q979lj",
		Options: &core.RecordOptions{
			PageSize: 10,
			PageNum:  1,
		},
	})
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	// 打印获取的表格字段信息
	respStr, _ := jsoniter.MarshalToString(resp)
	fmt.Printf("Get Table Fields: %s\n", respStr)
}

func TestWecomUpdateRecords(t *testing.T) {
	ctx := context.Background()
	// 创建客户端
	client, err := aitable.NewClient(ctx,
		option.WithPlatform(option.PlatformWeCom),
		option.WithWeComAuth("corpID", "secretKey"),
		option.WithTokenCache(&RedisTokenCache{
			client: redis.NewClient(&redis.Options{
				Addr:     "localhost:3306",
				Password: "rc_redis",
				DB:       2,
			}),
		}),
	)
	assert.NoError(t, err)
	assert.NotNil(t, client)

	// 获取记录服务
	service, err := aitable.GetRecordServiceFromClient[*TestModel](client)
	if err != nil {
		t.Fatalf("Failed to get record service: %v", err)
	}
	testRecord := &TestModel{
		RecordID: "YANBNM",
		UserID:   10077,
		UserName: "李四",
		// Gender:    "",
		// Hobby:     []string{"篮球", "足球"},
		Age:       100,
		AvatarURL: []core.ImageValue{{URL: "http://keaiming.yktime.cn/uploads/allimg/2020010410/yxtmfp3dwno.jpeg"}},
		// DataTime:  time.Now(),
		// Remark:    "这个用户很有才华2",
	}
	err = service.UpdateRecords(ctx, &core.UpdateRecordsRequest[*TestModel]{
		DocID:   "docidxxxx",
		SheetID: "q979lj",
		Records: []*TestModel{testRecord},
	}, core.RecordOptions{
		ZeroUpdateFields: []string{"备注"},
	})
	assert.NoError(t, err)
	assert.NotNil(t, testRecord)
}

func TestWecomDeleteRecords(t *testing.T) {
	ctx := context.Background()
	// 创建客户端
	client, err := aitable.NewClient(ctx,
		option.WithPlatform(option.PlatformWeCom),
		option.WithWeComAuth("corpID", "secretKey"),
		option.WithTokenCache(&RedisTokenCache{
			client: redis.NewClient(&redis.Options{
				Addr:     "localhost:3306",
				Password: "rc_redis",
				DB:       2,
			}),
		}),
	)
	assert.NoError(t, err)
	assert.NotNil(t, client)

	// 获取记录服务
	service, err := aitable.GetRecordServiceFromClient[*TestModel](client)
	if err != nil {
		t.Fatalf("Failed to get record service: %v", err)
	}
	err = service.DeleteRecords(ctx, &core.DeleteRecordsRequest{
		DocID:     "docidxxxx",
		SheetID:   "q979lj",
		RecordIDs: []string{"rmSSbT"},
	})
	assert.NoError(t, err)
}
