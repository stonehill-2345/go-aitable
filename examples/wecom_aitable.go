package example

import (
	"context"
	"fmt"
	"time"

	"github.com/stonehill-2345/go-aitable"
	"github.com/stonehill-2345/go-aitable/core"
	"github.com/stonehill-2345/go-aitable/core/api"
	"github.com/stonehill-2345/go-aitable/core/option"
)

// 业务结构体1：会员分佣
type MemberCommission struct {
	RecordId    string  `json:"record_id" name:"记录ID" type:"text"`
	Uid         string  `json:"uid" name:"用户UID" type:"text" sort:"idx1_desc_true"`
	TotalAmount float64 `json:"total_amount" name:"总分佣" type:"number"`
}

// 实现BusinessModel约束（极简）
func (m *MemberCommission) GetRecordID() string   { return m.RecordId }
func (m *MemberCommission) SetRecordID(id string) { m.RecordId = id }
func (m *MemberCommission) IsBusinessModel()      {}

// 业务结构体2：商品库存（完全不同的字段，无需修改SDK）
type ProductStock struct {
	RecordId   string  `json:"record_id" name:"记录ID" type:"text"`
	Sku        string  `json:"sku" name:"商品SKU" type:"text" sort:"idx1_asc_true"`
	StockCount int     `json:"stock_count" name:"库存数量" type:"number"`
	Price      float64 `json:"price" name:"商品单价" type:"number"`
}

func (p *ProductStock) GetRecordID() string   { return p.RecordId }
func (p *ProductStock) SetRecordID(id string) { p.RecordId = id }
func (p *ProductStock) IsBusinessModel()      {}

// 业务结构体3：用户信息（包含更多数据类型）
type UserInfo struct {
	RecordId  string            `json:"record_id" name:"记录ID" type:"text"`
	UserID    float64           `json:"user_id" name:"用户ID" type:"number"`
	UserName  string            `json:"user_name" name:"用户名" type:"text"`
	AvatarURL []core.ImageValue `json:"avatar_url" name:"头像" type:"image"`
	Gender    string            `json:"gender" name:"性别" type:"option"`
	Age       float64           `json:"age" name:"年龄" type:"number"`
	Hobby     []string          `json:"hobby" name:"爱好" type:"option"`
	DataTime  time.Time         `json:"data_time" name:"录入日期" type:"date"`
	Remark    string            `json:"remark" name:"备注" type:"text"`
}

func (u *UserInfo) GetRecordID() string   { return u.RecordId }
func (u *UserInfo) SetRecordID(id string) { u.RecordId = id }
func (u *UserInfo) IsBusinessModel()      {}

// WecomAitableExample 企微智能表使用示例
func WecomAitableExample() {
	ctx := context.Background()

	// 定义通用的选项参数
	commonOpts := []option.Option{
		option.WithPlatform(core.PlatformWeCom),
		option.WithWeComAuth("corp_id", "app_secret"),
		option.WithLoggerLevel(option.LoggerLevelInfo),
	}

	// 1. 创建客户端示例
	fmt.Println("=== 创建客户端示例 ===")
	client, err := aitable.NewClient(ctx, commonOpts...)
	if err != nil {
		fmt.Printf("Failed to create client: %v\n", err)
		return
	}
	fmt.Println("Created client successfully")

	// 2. 表格服务示例（创建表格）- 可选操作
	fmt.Println("\n=== 表格服务示例 ===")
	// 创建表格服务客户端
	// tableService, err := client.GetTableService()
	// if err != nil {
	// 	fmt.Printf("Failed to get table service: %v\n", err)
	// 	return
	// }

	// 注释：创建表格是可选操作，如果已经有表格可以跳过
	// createTableResp, err := tableService.CreateTable(ctx, &core.CreateTableRequest{
	// 	DocName:    "test_table",
	// 	DocType:    10,
	// 	AdminUsers: []string{"user_name"},
	// })
	// if err != nil {
	// 	fmt.Printf("Failed to create table: %v\n", err)
	// 	return
	// }
	// fmt.Printf("Created Table: DocID=%s, URL=%s\n", createTableResp.TableInfo.DocID, createTableResp.TableInfo.URL)

	// 获取表格信息
	// getSheetsResp, err := tableService.GetSheets(ctx, &core.GetSheetsRequest{
	// 	DocID:            "your_doc_id",
	// 	SheetID:          "your_sheet_id",
	// 	NeedAllTypeSheet: true,
	// })
	// if err != nil {
	// 	fmt.Printf("Failed to get sheets: %v\n", err)
	// 	return
	// }
	// fmt.Printf("Got sheets info\n")

	// 3. 泛型记录服务示例（用户信息）
	fmt.Println("\n=== 泛型记录服务示例 ===")
	userService, err := aitable.GetRecordService[*UserInfo](client)
	if err != nil {
		fmt.Printf("Failed to get user record service: %v\n", err)
		return
	}

	// 4. 创建记录示例
	fmt.Println("\n=== 创建记录示例 ===")
	newUser := &UserInfo{
		UserID:    1001,
		UserName:  "测试用户",
		Gender:    "男",
		Hobby:     []string{"篮球", "足球"},
		Age:       30,
		AvatarURL: []core.ImageValue{{URL: "https://example.com/avatar.jpg"}},
		DataTime:  time.Now(),
		Remark:    "这是一个测试用户",
	}

	createReq := &api.CreateRecordsRequest[*UserInfo]{
		DocID:   "your_doc_id",
		SheetID: "your_sheet_id",
		Records: []*UserInfo{newUser},
	}
	createResp, err := userService.CreateRecords(ctx, createReq)
	if err != nil {
		fmt.Printf("Failed to create user: %v\n", err)
		return
	}
	fmt.Printf("Created user with record IDs: %v\n", createResp.RecordIDs)

	// 更新本地对象的RecordID
	if len(createResp.RecordIDs) > 0 {
		newUser.SetRecordID(createResp.RecordIDs[0])
	}

	// 5. 查询记录示例
	fmt.Println("\n=== 查询记录示例 ===")
	getReq := &api.GetRecordsRequest{
		DocID:   "your_doc_id",
		SheetID: "your_sheet_id",
		Options: &option.RecordOptions{
			PageSize: 10,
			PageNum:  1,
		},
	}
	getResp, err := userService.GetRecords(ctx, getReq)
	if err != nil {
		fmt.Printf("Failed to get users: %v\n", err)
		return
	}
	fmt.Printf("Got %d users out of %d total\n", len(getResp.Records), getResp.Total)
	for i, user := range getResp.Records {
		fmt.Printf("User %d: ID=%v, Name=%s, Gender=%s\n", i+1, user.UserID, user.UserName, user.Gender)
	}

	// 6. 更新记录示例
	fmt.Println("\n=== 更新记录示例 ===")
	if newUser.GetRecordID() != "" {
		newUser.Age = 31
		newUser.Remark = "更新后的测试用户"

		updateReq := &api.UpdateRecordsRequest[*UserInfo]{
			DocID:   "your_doc_id",
			SheetID: "your_sheet_id",
			Records: []*UserInfo{newUser},
		}

		err = userService.UpdateRecords(ctx, updateReq, option.RecordOptions{
			UpdateFields: []string{"备注"},
		})
		if err != nil {
			fmt.Printf("Failed to update user: %v\n", err)
			return
		}
		fmt.Printf("Updated user with record ID: %s\n", newUser.GetRecordID())
	}

	// 7. 删除记录示例
	fmt.Println("\n=== 删除记录示例 ===")
	if newUser.GetRecordID() != "" {
		deleteReq := &api.DeleteRecordsRequest{
			DocID:     "your_doc_id",
			SheetID:   "your_sheet_id",
			RecordIDs: []string{newUser.GetRecordID()},
		}

		err = userService.DeleteRecords(ctx, deleteReq)
		if err != nil {
			fmt.Printf("Failed to delete user: %v\n", err)
			return
		}
		fmt.Printf("Deleted user with record ID: %s\n", newUser.GetRecordID())
	}

	// 8. 切换业务结构体：获取商品库存的泛型服务
	fmt.Println("\n=== 切换业务结构体示例 ===")
	stockService, err := aitable.GetRecordService[*ProductStock](client)
	if err != nil {
		fmt.Printf("Failed to get stock service: %v\n", err)
		return
	}

	// 商品库存查询示例
	stockGetReq := &api.GetRecordsRequest{
		DocID:   "your_doc_id",
		SheetID: "your_sheet_id",
	}
	stockGetResp, err := stockService.GetRecords(ctx, stockGetReq)
	if err != nil {
		fmt.Printf("Failed to get stocks: %v\n", err)
		return
	}
	fmt.Printf("Got %d stocks\n", len(stockGetResp.Records))

	// 9. 会员分佣记录服务示例
	fmt.Println("\n=== 会员分佣记录示例 ===")
	commissionService, err := aitable.GetRecordService[*MemberCommission](client)
	if err != nil {
		fmt.Printf("Failed to get commission service: %v\n", err)
		return
	}

	// 会员分佣查询示例
	commissionGetReq := &api.GetRecordsRequest{
		DocID:   "your_doc_id",
		SheetID: "your_sheet_id",
	}
	commissionGetResp, err := commissionService.GetRecords(ctx, commissionGetReq)
	if err != nil {
		fmt.Printf("Failed to get commissions: %v\n", err)
		return
	}
	fmt.Printf("Got %d commissions out of %d total\n", len(commissionGetResp.Records), commissionGetResp.Total)

	// 10. 切换平台提示（后续飞书/钉钉适配后）
	// fmt.Println("\n=== 切换平台示例 ===")
	// 注释：飞书/钉钉客户端示例
	// feishuClient, _ := aitable.NewClient(ctx, option.WithPlatform(option.PlatformFeiShu), option.WithFeiShuAuth("app_id", "app_secret"))
	// feishuStockService, _ := aitable.GetRecordServiceFromClient[*ProductStock](feishuClient)
	// fmt.Println("飞书客户端示例（需要飞书适配）")

	fmt.Println("\n=== 示例完成 ===")
}
