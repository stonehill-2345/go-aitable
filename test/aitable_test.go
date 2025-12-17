package test

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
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

// 包级变量，用于存储配置
var (
	wecomCorpID       string
	wecomAppSecret    string
	wecomDocAdmin     []string
	wecomDocID        string
	wecomSheetID      string
	wecomTestRecordID string
	redisAddr         string
	redisPassword     string
	redisDB           int
)

func init() {
	// 加载.env文件，从项目根目录加载
	if err := godotenv.Load("../.env"); err != nil {
		// 如果从项目根目录加载失败，尝试从当前目录加载
		if err := godotenv.Load(); err != nil {
			fmt.Println("Warning: .env file not found, using default values")
		}
	}

	wecomCorpID = os.Getenv("WECOM_CORP_ID")
	wecomAppSecret = os.Getenv("WECOM_APP_SECRET")
	wecomDocAdmin = func() []string {
		adminStr := os.Getenv("WECOM_DOC_ADMIN")
		if adminStr == "" {
			return []string{}
		}
		return strings.Split(adminStr, ",")
	}()
	wecomDocID = os.Getenv("WECOM_DOC_ID")
	wecomSheetID = os.Getenv("WECOM_SHEET_ID")
	wecomTestRecordID = os.Getenv("WECOM_TEST_RECORD_ID")
	redisAddr = os.Getenv("REDIS_ADDR")
	redisPassword = os.Getenv("REDIS_PASSWORD")
	redisDB = func() int {
		db, err := strconv.Atoi(os.Getenv("REDIS_DB"))
		if err != nil {
			return 2 // fallback to default DB 2
		}
		return db
	}()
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
	HomePage  []string          `json:"home_page" name:"个人主页" type:"url"`                        // 主页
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
			wecomCorpID,
			wecomAppSecret,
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
			wecomCorpID,
			wecomAppSecret,
		),
	)
	assert.NoError(t, err)
	assert.NotNil(t, client, "client should not be nil")
	if client == nil {
		return
	}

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
			wecomCorpID,
			wecomAppSecret,
		),
	)
	assert.NoError(t, err)
	assert.NotNil(t, client, "client should not be nil")
	if client == nil {
		return
	}

	genericService, err := aitable.GetRecordService[*TestModel](client)
	assert.NoError(t, err)
	assert.NotNil(t, genericService)
}

// TestWeComCreateTable 测试企微创建表格
func TestWeComCreateTable(t *testing.T) {
	ctx := context.Background()
	// 创建客户端
	client, err := aitable.NewClient(ctx,
		option.WithPlatform(core.PlatformWeCom),
		option.WithWeComAuth(
			wecomCorpID,
			wecomAppSecret,
		),
		option.WithTokenCache(&RedisTokenCache{
			client: redis.NewClient(&redis.Options{
				Addr:     redisAddr,
				Password: redisPassword,
				DB:       redisDB,
			}),
		}),
	)
	assert.NoError(t, err)
	assert.NotNil(t, client, "client should not be nil")
	if client == nil {
		return
	}

	// 获取表格服务
	tableService, err := client.GetTableService()
	if err != nil {
		t.Fatalf("Failed to get table service: %v", err)
	}
	resp, err := tableService.CreateTable(ctx, &api.CreateTableRequest{
		DocName:    "test_table",
		DocType:    10,
		AdminUsers: wecomDocAdmin,
	})
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.NotNil(t, resp.TableInfo)
	// 打印创建的表格信息
	fmt.Printf("Created Table: DocID=%s, URL=%s\n", resp.TableInfo.DocID, resp.TableInfo.URL)
}

// TestWeComGetTable 测试企微获取表格
func TestWeComGetTable(t *testing.T) {
	ctx := context.Background()
	// 创建客户端
	client, err := aitable.NewClient(ctx,
		option.WithPlatform(core.PlatformWeCom),
		option.WithWeComAuth(
			wecomCorpID,
			wecomAppSecret,
		),
		option.WithTokenCache(&RedisTokenCache{
			client: redis.NewClient(&redis.Options{
				Addr:     redisAddr,
				Password: redisPassword,
				DB:       redisDB,
			}),
		}),
	)
	assert.NoError(t, err)
	assert.NotNil(t, client, "client should not be nil")
	if client == nil {
		return
	}

	// 获取表格服务
	tableService, err := client.GetTableService()
	if err != nil {
		t.Fatalf("Failed to get table service: %v", err)
	}
	resp, err := tableService.GetSheets(ctx, &api.GetSheetsRequest{
		DocID:            wecomDocID,
		SheetID:          wecomSheetID,
		NeedAllTypeSheet: true,
	})
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	// 打印获取的表格信息
	respStr, _ := jsoniter.MarshalToString(resp)
	fmt.Printf("Get Table: %s\n", respStr)
}

// TestWeComCreateRecords 测试企微创建记录
func TestWeComCreateRecords(t *testing.T) {
	ctx := context.Background()
	// 创建客户端
	client, err := aitable.NewClient(ctx,
		option.WithPlatform(core.PlatformWeCom),
		option.WithWeComAuth(
			wecomCorpID,
			wecomAppSecret,
		),
		option.WithTokenCache(&RedisTokenCache{
			client: redis.NewClient(&redis.Options{
				Addr:     redisAddr,
				Password: redisPassword,
				DB:       redisDB,
			}),
		}),
		option.WithDebug(true),
	)
	assert.NoError(t, err)
	assert.NotNil(t, client, "client should not be nil")
	if client == nil {
		return
	}

	// 获取泛型记录服务，使用TestModel类型
	service, err := aitable.GetRecordService[*TestModel](client)
	if err != nil {
		t.Fatalf("Failed to get record service: %v", err)
	}

	testRecord := &TestModel{
		UserID:    1001,
		UserName:  "lisi",
		Gender:    "女",
		Hobby:     []string{"跑步", "游泳"},
		HomePage:  []string{"https://github.com/stonehill-2345/go-aitable"},
		Age:       30,
		AvatarURL: []core.ImageValue{{URL: "https://p1.itc.cn/q_70/images03/20230427/97e4cf398c1c453f98f8135b202479d6.jpeg"}},
		DataTime:  time.Now(),
		Remark:    "这个用户很有nice",
	}

	resp, err := service.CreateRecords(ctx, &api.CreateRecordsRequest[*TestModel]{
		DocID:   wecomDocID,
		SheetID: wecomSheetID,
		Records: []*TestModel{testRecord, testRecord},
	})
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	// 打印获取的表格字段信息
	respStr, _ := jsoniter.MarshalToString(resp)
	fmt.Printf("Get Table Fields: %s\n", respStr)
}

// TestWeComGetRecords 测试企微获取记录
func TestWeComGetRecords(t *testing.T) {
	ctx := context.Background()
	// 创建客户端
	client, err := aitable.NewClient(ctx,
		option.WithPlatform(core.PlatformWeCom),
		option.WithWeComAuth(
			wecomCorpID,
			wecomAppSecret,
		),
		option.WithTokenCache(&RedisTokenCache{
			client: redis.NewClient(&redis.Options{
				Addr:     redisAddr,
				Password: redisPassword,
				DB:       redisDB,
			}),
		}),
		option.WithLoggerLevel(option.LoggerLevelInfo),
	)
	assert.NoError(t, err)
	assert.NotNil(t, client, "client should not be nil")
	if client == nil {
		return
	}

	// 使用GetRecordService函数从客户端获取泛型记录服务
	service, err := aitable.GetRecordService[*TestModel](client)
	if err != nil {
		t.Fatalf("Failed to get record service: %v", err)
	}
	resp, err := service.GetRecords(ctx, &api.GetRecordsRequest{
		DocID:   wecomDocID,
		SheetID: wecomSheetID,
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

// TestWeComUpdateRecords 测试企微更新记录
func TestWeComUpdateRecords(t *testing.T) {
	ctx := context.Background()
	// 创建客户端
	client, err := aitable.NewClient(ctx,
		option.WithPlatform(core.PlatformWeCom),
		option.WithWeComAuth(
			wecomCorpID,
			wecomAppSecret,
		),
		option.WithTokenCache(&RedisTokenCache{
			client: redis.NewClient(&redis.Options{
				Addr:     redisAddr,
				Password: redisPassword,
				DB:       redisDB,
			}),
		}),
	)
	assert.NoError(t, err)
	assert.NotNil(t, client, "client should not be nil")
	if client == nil {
		return
	}

	// 使用GetRecordService函数从客户端获取泛型记录服务
	service, err := aitable.GetRecordService[*TestModel](client)
	if err != nil {
		t.Fatalf("Failed to get record service: %v", err)
	}
	testRecord := &TestModel{
		RecordID: wecomTestRecordID,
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
		DocID:   wecomDocID,
		SheetID: wecomSheetID,
		Records: []*TestModel{testRecord},
	}, option.RecordOptions{
		UpdateFields: []string{"头像"},
	})
	assert.NoError(t, err)
	assert.NotNil(t, testRecord)
}

// TestWeComDeleteRecords 测试企微删除记录
func TestWeComDeleteRecords(t *testing.T) {
	ctx := context.Background()
	// 创建客户端
	client, err := aitable.NewClient(ctx,
		option.WithPlatform(core.PlatformWeCom),
		option.WithWeComAuth(
			wecomCorpID,
			wecomAppSecret,
		),
		option.WithTokenCache(&RedisTokenCache{
			client: redis.NewClient(&redis.Options{
				Addr:     redisAddr,
				Password: redisPassword,
				DB:       redisDB,
			}),
		}),
	)
	assert.NoError(t, err)
	assert.NotNil(t, client, "client should not be nil")
	if client == nil {
		return
	}

	// 获取记录服务
	service, err := aitable.GetRecordService[*TestModel](client)
	if err != nil {
		t.Fatalf("Failed to get record service: %v", err)
	}
	err = service.DeleteRecords(ctx, &api.DeleteRecordsRequest{
		DocID:     wecomDocID,
		SheetID:   wecomSheetID,
		RecordIDs: []string{wecomTestRecordID},
	})
	assert.NoError(t, err)
}
