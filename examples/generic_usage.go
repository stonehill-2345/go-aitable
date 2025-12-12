package example

import (
	"context"
	"fmt"

	"github.com/stonehill-2345/go-aitable"
	"github.com/stonehill-2345/go-aitable/api"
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

// GenericUsageExample 泛型使用示例
func GenericUsageExample() {
	ctx := context.Background()

	// 1. 初始化企微泛型客户端（T为WeComConfig）
	client, err := aitable.NewClient[option.WeComConfig](ctx,
		option.WithPlatform(option.PlatformWeCom),
		option.WithWeComAuth("corp_id", "app_secret"),
	)
	if err != nil {
		fmt.Printf("Failed to create client: %v\n", err)
		return
	}

	// 2. 获取泛型记录服务（T为MemberCommission）
	commissionService, err := aitable.GetRecordService[*MemberCommission](client)
	if err != nil {
		fmt.Printf("Failed to get commission service: %v\n", err)
		return
	}
	// 3. 泛型查询（无需修改SDK，直接适配MemberCommission）
	getReq := &api.GetRecordsRequest{
		DocID:   "docid",
		SheetID: "sheetid",
	}
	getResp, err := commissionService.GetRecords(ctx, getReq)
	if err != nil {
		fmt.Printf("Failed to get commissions: %v\n", err)
		return
	}
	fmt.Printf("Got %d commissions out of %d total\n", len(getResp.Records), getResp.Total)

	// 4. 切换业务结构体：获取ProductStock的泛型服务（完全复用SDK逻辑）
	stockService, err := aitable.GetRecordService[*ProductStock](client)
	if err != nil {
		fmt.Printf("Failed to get stock service: %v\n", err)
		return
	}
	getStockReq := &api.GetRecordsRequest{
		DocID:   "docid",
		SheetID: "stocksheetid",
	}
	getStockResp, err := stockService.GetRecords(ctx, getStockReq)
	if err != nil {
		fmt.Printf("Failed to get stocks: %v\n", err)
		return
	}
	fmt.Printf("Got %d stocks\n", len(getStockResp.Records))

	// 5. 创建新记录示例
	newStock := &ProductStock{
		Sku:        "SKU001",
		StockCount: 100,
		Price:      99.99,
	}
	createReq := &api.CreateRecordsRequest[*ProductStock]{
		DocID:   "docid",
		SheetID: "stocksheetid",
		Records: []*ProductStock{newStock},
	}
	createResp, err := stockService.CreateRecords(ctx, createReq)
	if err != nil {
		fmt.Printf("Failed to create stock: %v\n", err)
		return
	}
	fmt.Printf("Created stock with record IDs: %v\n", createResp.RecordIDs)

	// 6. 切换平台（后续飞书/钉钉适配后，仅需修改WithPlatform和配置）
	// feishuClient, _ := aitable.NewClient[feishu.FeishuConfig](ctx, option.WithPlatform(aitable.PlatformFeiShu))
	// feishuStockService, _ := feishuClient.GetService[aitable.RecordService[*ProductStock]]()
}
