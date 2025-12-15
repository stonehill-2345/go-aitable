package test

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/joho/godotenv"
	jsoniter "github.com/json-iterator/go"
	"github.com/redis/go-redis/v9"
	"github.com/stonehill-2345/go-aitable"
	"github.com/stonehill-2345/go-aitable/core"
	"github.com/stonehill-2345/go-aitable/core/api"
	"github.com/stonehill-2345/go-aitable/core/option" // 导入企微适配器包，触发init()函数注册平台
	"github.com/stretchr/testify/assert"
)

func init() {
	// 加载.env文件
	if err := godotenv.Load(); err != nil {
		fmt.Println("Warning: .env file not found, using default values")
	}
}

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
		option.WithPlatform(core.PlatformWeCom),
		option.WithWeComAuth(
			os.Getenv("WECOM_CORP_ID"),
			os.Getenv("WECOM_SECRET_KEY"),
		),
	)
	assert.NoError(t, err)
	assert.NotNil(t, c)
}

func TestGetTableService(t *testing.T) {
	ctx := context.Background()
	// 创建客户端
	client, err := aitable.NewClient(ctx,
		option.WithPlatform(core.PlatformWeCom),
		option.WithWeComAuth(
			os.Getenv("WECOM_CORP_ID"),
			os.Getenv("WECOM_APP_SECRET"),
		),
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

func TestGetRecordService(t *testing.T) {
	ctx := context.Background()

	// 测试获取泛型记录服务
	client, err := aitable.NewClient(ctx,
		option.WithPlatform(core.PlatformWeCom),
		option.WithWeComAuth(
			os.Getenv("WECOM_CORP_ID"),
			os.Getenv("WECOM_APP_SECRET"),
		),
	)
	assert.NoError(t, err)
	assert.NotNil(t, client)

	genericService, err := aitable.GetRecordService[*TestModel](client)
	assert.NoError(t, err)
	assert.NotNil(t, genericService)
}

func TestWeComCreateTable(t *testing.T) {
	ctx := context.Background()
	// 创建客户端
	client, err := aitable.NewClient(ctx,
		option.WithPlatform(core.PlatformWeCom),
		option.WithWeComAuth(
			os.Getenv("WECOM_CORP_ID"),
			os.Getenv("WECOM_APP_SECRET"),
		),
		option.WithTokenCache(&RedisTokenCache{
			client: redis.NewClient(&redis.Options{
				Addr:     os.Getenv("REDIS_ADDR"),
				Password: os.Getenv("REDIS_PASSWORD"),
				DB: func() int {
					db, err := strconv.Atoi(os.Getenv("REDIS_DB"))
					if err != nil {
						return 2 // fallback to default DB 2
					}
					return db
				}(),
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
	resp, err := tableService.CreateTable(ctx, &api.CreateTableRequest{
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

func TestWeComGetTable(t *testing.T) {
	ctx := context.Background()
	// 创建客户端
	client, err := aitable.NewClient(ctx,
		option.WithPlatform(core.PlatformWeCom),
		option.WithWeComAuth(
			os.Getenv("WECOM_CORP_ID"),
			os.Getenv("WECOM_APP_SECRET"),
		),
		option.WithTokenCache(&RedisTokenCache{
			client: redis.NewClient(&redis.Options{
				Addr:     os.Getenv("REDIS_ADDR"),
				Password: os.Getenv("REDIS_PASSWORD"),
				DB: func() int {
					db, err := strconv.Atoi(os.Getenv("REDIS_DB"))
					if err != nil {
						return 2 // fallback to default DB 2
					}
					return db
				}(),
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
	resp, err := tableService.GetSheets(ctx, &api.GetSheetsRequest{
		DocID:            os.Getenv("WECOM_DOC_ID"),
		SheetID:          os.Getenv("WECOM_SHEET_ID"),
		NeedAllTypeSheet: true,
	})
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	// 打印获取的表格信息
	respStr, _ := jsoniter.MarshalToString(resp)
	fmt.Printf("Get Table: %s\n", respStr)
}

func TestWeCreateRecords(t *testing.T) {
	ctx := context.Background()
	// 创建客户端
	client, err := aitable.NewClient(ctx,
		option.WithPlatform(core.PlatformWeCom),
		option.WithWeComAuth(
			os.Getenv("WECOM_CORP_ID"),
			os.Getenv("WECOM_APP_SECRET"),
		),
		option.WithTokenCache(&RedisTokenCache{
			client: redis.NewClient(&redis.Options{
				Addr:     os.Getenv("REDIS_ADDR"),
				Password: os.Getenv("REDIS_PASSWORD"),
				DB: func() int {
					db, err := strconv.Atoi(os.Getenv("REDIS_DB"))
					if err != nil {
						return 2 // fallback to default DB 2
					}
					return db
				}(),
			}),
		}),
		option.WithLoggerLevel(option.LoggerLevelInfo),
	)
	assert.NoError(t, err)
	assert.NotNil(t, client)

	// 获取泛型记录服务，使用TestModel类型
	service, err := aitable.GetRecordService[*TestModel](client)
	if err != nil {
		t.Fatalf("Failed to get record service: %v", err)
	}

	testRecord := &TestModel{
		UserID:    1001,
		UserName:  "zhangsan",
		Gender:    "男",
		Hobby:     []string{"篮球", "足球"},
		Age:       30,
		AvatarURL: []core.ImageValue{{URL: "https://s1.aigei.com/src/img/png/47/4749c783cf74474ea7c3f600dbcb7e8f.png?imageMogr2/auto-orient/thumbnail/!560x560r/gravity/Center/crop/560x560/quality/85/%7CimageView2/2/w/560&e=2051020800&token=P7S2Xpzfz11vAkASLTkfHN7Fw-oOZBecqeJaxypL:tKHv2hyZiHb9cNzls_9E0X3MzOA="}},
		DataTime:  time.Now(),
		Remark:    "这个用2",
	}

	resp, err := service.CreateRecords(ctx, &api.CreateRecordsRequest[*TestModel]{
		DocID:   os.Getenv("WECOM_DOC_ID"),
		SheetID: os.Getenv("WECOM_SHEET_ID"),
		Records: []*TestModel{testRecord, testRecord},
	})
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	// 打印获取的表格字段信息
	respStr, _ := jsoniter.MarshalToString(resp)
	fmt.Printf("Get Table Fields: %s\n", respStr)
}

func TestWeComGetRecords(t *testing.T) {
	ctx := context.Background()
	// 创建客户端
	client, err := aitable.NewClient(ctx,
		option.WithPlatform(core.PlatformWeCom),
		option.WithWeComAuth(
			os.Getenv("WECOM_CORP_ID"),
			os.Getenv("WECOM_APP_SECRET"),
		),
		option.WithTokenCache(&RedisTokenCache{
			client: redis.NewClient(&redis.Options{
				Addr:     os.Getenv("REDIS_ADDR"),
				Password: os.Getenv("REDIS_PASSWORD"),
				DB: func() int {
					db, err := strconv.Atoi(os.Getenv("REDIS_DB"))
					if err != nil {
						return 2 // fallback to default DB 2
					}
					return db
				}(),
			}),
		}),
		option.WithLoggerLevel(option.LoggerLevelInfo),
	)
	assert.NoError(t, err)
	assert.NotNil(t, client)

	// 使用GetRecordService函数从客户端获取泛型记录服务
	service, err := aitable.GetRecordService[*TestModel](client)
	if err != nil {
		t.Fatalf("Failed to get record service: %v", err)
	}
	resp, err := service.GetRecords(ctx, &api.GetRecordsRequest{
		DocID:   os.Getenv("WECOM_DOC_ID"),
		SheetID: os.Getenv("WECOM_SHEET_ID"),
		Options: &option.RecordOptions{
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

func TestWeComUpdateRecords(t *testing.T) {
	ctx := context.Background()
	// 创建客户端
	client, err := aitable.NewClient(ctx,
		option.WithPlatform(core.PlatformWeCom),
		option.WithWeComAuth(
			os.Getenv("WECOM_CORP_ID"),
			os.Getenv("WECOM_APP_SECRET"),
		),
		option.WithTokenCache(&RedisTokenCache{
			client: redis.NewClient(&redis.Options{
				Addr:     os.Getenv("REDIS_ADDR"),
				Password: os.Getenv("REDIS_PASSWORD"),
				DB: func() int {
					db, err := strconv.Atoi(os.Getenv("REDIS_DB"))
					if err != nil {
						return 2 // fallback to default DB 2
					}
					return db
				}(),
			}),
		}),
	)
	assert.NoError(t, err)
	assert.NotNil(t, client)

	// 使用GetRecordService函数从客户端获取泛型记录服务
	service, err := aitable.GetRecordService[*TestModel](client)
	if err != nil {
		t.Fatalf("Failed to get record service: %v", err)
	}
	testRecord := &TestModel{
		RecordID: os.Getenv("WECOM_TEST_RECORD_ID"),
		UserID:   10077,
		UserName: "d上贡",
		// Gender:    "",
		// Hobby:     []string{"篮球", "足球"},
		Age:       100,
		AvatarURL: []core.ImageValue{{URL: "http://keaiming.yktime.cn/uploads/allimg/2020010410/yxtmfp3dwno.jpeg"}},
		// DataTime:  time.Now(),
		// Remark:    "这个用户很有才华2",
	}
	err = service.UpdateRecords(ctx, &api.UpdateRecordsRequest[*TestModel]{
		DocID:   os.Getenv("WECOM_DOC_ID"),
		SheetID: os.Getenv("WECOM_SHEET_ID"),
		Records: []*TestModel{testRecord},
	}, option.RecordOptions{
		UpdateFields: []string{"头像"},
	})
	assert.NoError(t, err)
	assert.NotNil(t, testRecord)
}

func TestWeComDeleteRecords(t *testing.T) {
	ctx := context.Background()
	// 创建客户端
	client, err := aitable.NewClient(ctx,
		option.WithPlatform(core.PlatformWeCom),
		option.WithWeComAuth(
			os.Getenv("WECOM_CORP_ID"),
			os.Getenv("WECOM_APP_SECRET"),
		),
		option.WithTokenCache(&RedisTokenCache{
			client: redis.NewClient(&redis.Options{
				Addr:     os.Getenv("REDIS_ADDR"),
				Password: os.Getenv("REDIS_PASSWORD"),
				DB: func() int {
					db, err := strconv.Atoi(os.Getenv("REDIS_DB"))
					if err != nil {
						return 2 // fallback to default DB 2
					}
					return db
				}(),
			}),
		}),
	)
	assert.NoError(t, err)
	assert.NotNil(t, client)

	// 获取记录服务
	service, err := aitable.GetRecordService[*TestModel](client)
	if err != nil {
		t.Fatalf("Failed to get record service: %v", err)
	}
	err = service.DeleteRecords(ctx, &api.DeleteRecordsRequest{
		DocID:     os.Getenv("WECOM_DOC_ID"),
		SheetID:   os.Getenv("WECOM_SHEET_ID"),
		RecordIDs: []string{os.Getenv("WECOM_TEST_RECORD_ID")},
	})
	assert.NoError(t, err)
}
